package fusion

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/kiplagatcollins/fusion-orm/dialect"
	"github.com/kiplagatcollins/fusion-orm/dialect/feature"
	"github.com/kiplagatcollins/fusion-orm/dialect/gaussdb"
	"github.com/kiplagatcollins/fusion-orm/dialect/mysql"
	"github.com/kiplagatcollins/fusion-orm/dialect/oracle"
	"github.com/kiplagatcollins/fusion-orm/dialect/sqlserver"
	"github.com/kiplagatcollins/fusion-orm/dialect/tidb"
	"github.com/kiplagatcollins/fusion-orm/logger"
	"github.com/kiplagatcollins/fusion-orm/schema"
)

// fakeResult reports a fixed LastInsertId/RowsAffected for the execSQL
// LastInsertId-capture test.
type fakeResult struct {
	id   int64
	rows int64
	err  error
}

func (r fakeResult) LastInsertId() (int64, error) { return r.id, r.err }
func (r fakeResult) RowsAffected() (int64, error) { return r.rows, nil }

// execStubPool is a ConnPool whose ExecContext returns a canned Result.
type execStubPool struct{ result sql.Result }

func (p *execStubPool) PrepareContext(context.Context, string) (*sql.Stmt, error) {
	return nil, errors.New("not supported")
}
func (p *execStubPool) ExecContext(context.Context, string, ...any) (sql.Result, error) {
	return p.result, nil
}
func (p *execStubPool) QueryContext(context.Context, string, ...any) (*sql.Rows, error) {
	return nil, errors.New("not supported")
}
func (p *execStubPool) QueryRowContext(context.Context, string, ...any) *sql.Row {
	return nil
}

func openNoPing(t *testing.T, d dialect.Dialector) *DB {
	t.Helper()
	db, err := Open(d, &Config{Logger: logger.Discard, DisableAutomaticPing: true})
	if err != nil {
		t.Fatalf("Open(%s): %v", d.Name(), err)
	}
	t.Cleanup(func() {
		if pool, err := db.DB(); err == nil {
			_ = pool.Close()
		}
	})
	return db
}

// TestExecSQLLastInsertID covers the regression where fusion:last_insert_id
// was read by backfillFromLastInsertID but never written, leaving
// MySQL/TiDB/SQL Server/Oracle inserts without their generated key.
func TestExecSQLLastInsertID(t *testing.T) {
	db := openNoPing(t, mysql.Open("u:p@tcp(localhost:3306)/db"))
	db.Statement.ConnPool = &execStubPool{result: fakeResult{id: 42, rows: 1}}

	db.execSQL("INSERT INTO t (a) VALUES (?)", []any{"x"})

	raw, ok := db.Statement.Get("fusion:last_insert_id")
	if !ok {
		t.Fatal("fusion:last_insert_id was not set")
	}
	if id, _ := raw.(int64); id != 42 {
		t.Errorf("last_insert_id = %v, want 42", raw)
	}
	if db.RowsAffected != 1 {
		t.Errorf("RowsAffected = %d, want 1", db.RowsAffected)
	}
}

// TestBackfillFromLastInsertID checks the captured id is applied to the
// model's primary key.
func TestBackfillFromLastInsertID(t *testing.T) {
	db := openNoPing(t, mysql.Open("u:p@tcp(localhost:3306)/db"))
	db.Statement.Model = &dialectUser{}
	table, err := db.modelTable()
	if err != nil {
		t.Fatalf("modelTable: %v", err)
	}
	db.Statement.Set("fusion:last_insert_id", int64(7))

	user := &dialectUser{Email: "a@example.com", Name: "Ada"}
	value := reflect.ValueOf(user).Elem()
	backfillFromLastInsertID(db, []reflect.Value{value}, table)
	if user.ID != 7 {
		t.Errorf("ID = %d, want 7", user.ID)
	}
}

// TestTiDBCatalogQueries verifies TiDB forwards MySQL's catalog introspection
// instead of falling back to PostgreSQL's current_schema().
func TestTiDBCatalogQueries(t *testing.T) {
	d := tidb.Open("u:p@tcp(localhost:4000)/db")
	c, ok := d.(dialect.CatalogQueries)
	if !ok {
		t.Fatal("tidb does not implement dialect.CatalogQueries")
	}
	if got := c.TableExistsQuery(); !strings.Contains(got, "DATABASE()") || strings.Contains(got, "current_schema") {
		t.Errorf("TableExistsQuery = %q", got)
	}
	if got := c.ColumnsQuery(); !strings.Contains(got, "DATABASE()") || strings.Contains(got, "current_schema") {
		t.Errorf("ColumnsQuery = %q", got)
	}
}

// TestGaussDBDoesNotAdvertiseInsertOnConflict guards the openGauss bug where
// ON CONFLICT was advertised but rejected by the server.
func TestGaussDBDoesNotAdvertiseInsertOnConflict(t *testing.T) {
	d := gaussdb.Open("host=localhost user=u dbname=db")
	if d.Features().Has(feature.InsertOnConflict) {
		t.Error("gaussdb advertises InsertOnConflict")
	}
}

// TestSQLServerBindPlaceholders verifies go-mssqldb's @pN positional syntax
// and that ToSQL interpolates it.
func TestSQLServerBindPlaceholders(t *testing.T) {
	d := sqlserver.Open("sqlserver://u:p@localhost?database=db")
	if got := string(d.BindVarTo(nil, 3)); got != "@p3" {
		t.Errorf("BindVarTo(3) = %q, want @p3", got)
	}
	got := dialect.Explain(d, "SELECT * FROM t WHERE a = @p1 AND b = @p2", 1, "x")
	want := "SELECT * FROM t WHERE a = 1 AND b = 'x'"
	if got != want {
		t.Errorf("Explain = %q, want %q", got, want)
	}
}

// TestInternalPKConditionsAreQuoted guards the Oracle regression where the
// primary-key fragment was injected unquoted, folding to uppercase and
// failing against quoted lowercase columns.
func TestInternalPKConditionsAreQuoted(t *testing.T) {
	t.Run("first", func(t *testing.T) {
		db := openDryRun(t, oracle.Open("oracle://u:p@localhost:1521/svc"))
		var user dialectUser
		tx := db.First(&user, 1)
		got := string(tx.Statement.SQL)
		if want := `SELECT * FROM "dialect_users" WHERE "id" = :1 ORDER BY "id" ASC OFFSET :2 ROWS FETCH NEXT :3 ROWS ONLY`; got != want {
			t.Errorf("SQL = %q, want %q", got, want)
		}
	})
	t.Run("save", func(t *testing.T) {
		db := openDryRun(t, oracle.Open("oracle://u:p@localhost:1521/svc"))
		tx := db.Save(&dialectUser{ID: 5, Email: "a@example.com", Name: "Ada"})
		got := string(tx.Statement.SQL)
		if want := `UPDATE "dialect_users" SET "email" = :1, "name" = :2 WHERE "id" = :3`; got != want {
			t.Errorf("SQL = %q, want %q", got, want)
		}
	})
}

// TestGeneratedKeyCapabilities checks the per-dialect mechanisms used to
// populate autoincrement keys on Create.
func TestGeneratedKeyCapabilities(t *testing.T) {
	tests := []struct {
		name      string
		d         dialect.Dialector
		inserts   bool // InsertMultiRow
		returning bool
		output    bool
		into      bool
	}{
		{"mysql", mysql.Open("u:p@tcp(x)/d"), true, false, false, false},
		{"sqlserver", sqlserver.Open("sqlserver://u:p@x?database=d"), true, false, true, false},
		{"oracle", oracle.Open("oracle://u:p@x:1521/s"), false, false, false, true},
		{"gaussdb", gaussdb.Open("host=x"), true, true, false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := tc.d.Features()
			if got := f.Has(feature.InsertMultiRow); got != tc.inserts {
				t.Errorf("InsertMultiRow = %v, want %v", got, tc.inserts)
			}
			if got := f.Has(feature.InsertReturning); got != tc.returning {
				t.Errorf("InsertReturning = %v, want %v", got, tc.returning)
			}
			if got := f.Has(feature.Output); got != tc.output {
				t.Errorf("Output = %v, want %v", got, tc.output)
			}
			if got := f.Has(feature.ReturningInto); got != tc.into {
				t.Errorf("ReturningInto = %v, want %v", got, tc.into)
			}
		})
	}
}

// TestCoerceKey covers Oracle returning NUMBER join values as strings.
func TestCoerceKey(t *testing.T) {
	intField := &schema.Field{IndirectType: reflect.TypeFor[int64]()}
	strField := &schema.Field{IndirectType: reflect.TypeFor[string]()}

	cases := []struct {
		name  string
		value any
		field *schema.Field
		want  any
	}{
		{"string to int", "42", intField, int64(42)},
		{"bytes to int", []byte("42"), intField, int64(42)},
		{"float to int", float64(42), intField, int64(42)},
		{"int stays", int64(42), intField, int64(42)},
		{"bytes to string", []byte("x"), strField, "x"},
	}
	for _, tc := range cases {
		if got := coerceKey(tc.value, tc.field); got != tc.want {
			t.Errorf("%s: coerceKey(%v) = %v (%T), want %v (%T)", tc.name, tc.value, got, got, tc.want, tc.want)
		}
	}
}
