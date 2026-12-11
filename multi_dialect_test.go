package fusion

import (
	"context"
	"os"
	"testing"

	"github.com/kiplagatcollins/fusion-orm/clause"
	"github.com/kiplagatcollins/fusion-orm/dialect"
	"github.com/kiplagatcollins/fusion-orm/dialect/gaussdb"
	"github.com/kiplagatcollins/fusion-orm/dialect/mysql"
	"github.com/kiplagatcollins/fusion-orm/dialect/oracle"
	"github.com/kiplagatcollins/fusion-orm/dialect/sqlite"
	"github.com/kiplagatcollins/fusion-orm/dialect/sqlserver"
	"github.com/kiplagatcollins/fusion-orm/dialect/tidb"
	"github.com/kiplagatcollins/fusion-orm/logger"
)

type dialectUser struct {
	ID    int64  `fusion:"pk,autoincrement"`
	Email string `fusion:"unique"`
	Name  string
}

// openDryRun builds a DryRun session over d. Open never dials the server
// (sql.Open is lazy and the automatic ping is disabled), so no database is
// required.
func openDryRun(t *testing.T, d dialect.Dialector) *DB {
	t.Helper()
	db, err := Open(d, &Config{
		Logger:               logger.Discard,
		DryRun:               true,
		DisableAutomaticPing: true,
	})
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

func TestNewDialectsDryRunInsert(t *testing.T) {
	tests := []struct {
		name string
		d    dialect.Dialector
		want string
		vars int
	}{
		{
			"mysql",
			mysql.Open("user:pass@tcp(localhost:3306)/db"),
			"INSERT INTO `dialect_users` (`email`, `name`) VALUES (?, ?)",
			2,
		},
		{
			"tidb",
			tidb.Open("user:pass@tcp(localhost:4000)/db"),
			"INSERT INTO `dialect_users` (`email`, `name`) VALUES (?, ?)",
			2,
		},
		{
			"sqlserver",
			sqlserver.Open("sqlserver://user:pass@localhost?database=db"),
			"INSERT INTO [dialect_users] ([email], [name]) OUTPUT INSERTED.[id] VALUES (@p1, @p2)",
			2,
		},
		{
			"gaussdb",
			gaussdb.Open("host=localhost user=u dbname=db"),
			`INSERT INTO "dialect_users" ("email", "name") VALUES ($1, $2) RETURNING "id"`,
			2,
		},
		{
			"oracle",
			oracle.Open("oracle://user:pass@localhost:1521/svc"),
			`INSERT INTO "dialect_users" ("email", "name") VALUES (:1, :2) RETURNING "id" INTO :3`,
			3,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db := openDryRun(t, tc.d)
			tx := db.Create(&dialectUser{Email: "a@example.com", Name: "Ada"})
			if tx.Error != nil {
				t.Fatalf("Create: %v", tx.Error)
			}
			if got := string(tx.Statement.SQL); got != tc.want {
				t.Errorf("SQL = %q, want %q", got, tc.want)
			}
			if len(tx.Statement.Vars) != tc.vars {
				t.Errorf("vars = %v, want %d", tx.Statement.Vars, tc.vars)
			}
		})
	}
}

func TestMySQLFamilyUpsertDryRun(t *testing.T) {
	for _, d := range []dialect.Dialector{
		mysql.Open("user:pass@tcp(localhost:3306)/db"),
		tidb.Open("user:pass@tcp(localhost:4000)/db"),
	} {
		t.Run(string(d.Name()), func(t *testing.T) {
			db := openDryRun(t, d)
			tx := db.Clauses(clause.OnConflict{
				Columns:       []string{"email"},
				UpdateColumns: []string{"name"},
			}).Create(&dialectUser{Email: "a@example.com", Name: "Ada"})
			if tx.Error != nil {
				t.Fatalf("Create: %v", tx.Error)
			}
			got := string(tx.Statement.SQL)
			want := "INSERT INTO `dialect_users` (`email`, `name`) VALUES (?, ?) ON DUPLICATE KEY UPDATE `name` = VALUES(`name`)"
			if got != want {
				t.Errorf("SQL = %q, want %q", got, want)
			}
		})
	}
}

func TestPaginationDryRun(t *testing.T) {
	tests := []struct {
		name string
		d    dialect.Dialector
		want string
	}{
		{
			"mysql",
			mysql.Open("user:pass@tcp(localhost:3306)/db"),
			"SELECT * FROM `dialect_users` WHERE name = ? ORDER BY id LIMIT ? OFFSET ?",
		},
		{
			"sqlserver",
			sqlserver.Open("sqlserver://user:pass@localhost?database=db"),
			"SELECT * FROM [dialect_users] WHERE name = @p1 ORDER BY id OFFSET @p2 ROWS FETCH NEXT @p3 ROWS ONLY",
		},
		{
			"oracle",
			oracle.Open("oracle://user:pass@localhost:1521/svc"),
			`SELECT * FROM "dialect_users" WHERE name = :1 ORDER BY id OFFSET :2 ROWS FETCH NEXT :3 ROWS ONLY`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db := openDryRun(t, tc.d)
			var users []dialectUser
			tx := db.Where("name = ?", "Ada").Order("id").Limit(10).Offset(20).Find(&users)
			if tx.Error != nil {
				t.Fatalf("Find: %v", tx.Error)
			}
			if got := string(tx.Statement.SQL); got != tc.want {
				t.Errorf("SQL = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestSQLiteStillGolden guards the shared clause changes against SQLite
// regressions.
func TestSQLiteStillGolden(t *testing.T) {
	db := openDryRun(t, sqlite.Open("file::memory:?cache=shared"))
	var users []dialectUser
	tx := db.Where("name = ?", "Ada").Order("id").Limit(10).Offset(20).Find(&users)
	want := `SELECT * FROM "dialect_users" WHERE name = ? ORDER BY id LIMIT ? OFFSET ?`
	if got := string(tx.Statement.SQL); got != want {
		t.Errorf("SQL = %q, want %q", got, want)
	}
}

// Integration tests run only when the corresponding DSN is present; they
// never start a server, matching the project's no-daemons policy.
func TestIntegrationNewDialects(t *testing.T) {
	cases := []struct {
		name string
		env  string
		open func(string) dialect.Dialector
	}{
		{"mysql", "FUSION_TEST_MYSQL_DSN", mysql.Open},
		{"tidb", "FUSION_TEST_TIDB_DSN", tidb.Open},
		{"sqlserver", "FUSION_TEST_MSSQL_DSN", sqlserver.Open},
		{"gaussdb", "FUSION_TEST_GAUSSDB_DSN", gaussdb.Open},
		{"oracle", "FUSION_TEST_ORACLE_DSN", oracle.Open},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dsn := os.Getenv(tc.env)
			if dsn == "" {
				t.Skipf("%s is not set", tc.env)
			}
			db, err := Open(tc.open(dsn), &Config{Logger: logger.Discard})
			if err != nil {
				t.Fatalf("Open: %v", err)
			}
			t.Cleanup(func() {
				if pool, err := db.DB(); err == nil {
					_ = pool.Close()
				}
			})
			if err := autoMigrate(db); err != nil {
				t.Fatalf("AutoMigrate: %v", err)
			}
			user := dialectUser{Email: tc.name + "@example.com", Name: "Ada"}
			if err := db.Create(&user).Error; err != nil {
				t.Fatalf("Create: %v", err)
			}
			var got dialectUser
			if err := db.Where("email = ?", user.Email).First(&got).Error; err != nil {
				t.Fatalf("First: %v", err)
			}
			if got.Name != "Ada" {
				t.Errorf("Name = %q", got.Name)
			}
			if err := db.Where("email = ?", user.Email).Delete(&dialectUser{}).Error; err != nil {
				t.Fatalf("Delete: %v", err)
			}
		})
	}
}

// autoMigrate runs AutoMigrate over the shared test model.
func autoMigrate(db *DB) error {
	m, err := db.Migrator()
	if err != nil {
		return err
	}
	return m.AutoMigrate(context.Background(), dialectUser{})
}
