package clause

import (
	"testing"

	"github.com/kiplagatcollins/fusion-orm/dialect"
	"github.com/kiplagatcollins/fusion-orm/dialect/mysql"
	"github.com/kiplagatcollins/fusion-orm/dialect/oracle"
	"github.com/kiplagatcollins/fusion-orm/dialect/sqlserver"
)

// stackBuilder renders clauses in order while exposing their names to
// renderers that need sibling clauses (pagination, upsert forms).
type stackBuilder struct {
	buf     []byte
	vars    []any
	d       dialect.Dialector
	clauses map[string]Interface
}

func newStackBuilder(d dialect.Dialector) *stackBuilder {
	return &stackBuilder{d: d, clauses: map[string]Interface{}}
}

func (b *stackBuilder) add(cs ...Interface) *stackBuilder {
	for _, c := range cs {
		b.clauses[c.Name()] = c
	}
	return b
}

func (b *stackBuilder) build() (string, []any) {
	for _, name := range []string{
		"insert", "values", "on_conflict", "update", "delete", "from", "where",
		"order", "limit", "offset", "returning",
	} {
		c := b.clauses[name]
		if c == nil {
			continue
		}
		start := len(b.buf)
		if start > 0 {
			b.buf = append(b.buf, ' ')
			start++
		}
		c.Build(b)
		if len(b.buf) == start && start > 0 {
			b.buf = b.buf[:start-1]
		}
	}
	return string(b.buf), b.vars
}

func (b *stackBuilder) WriteString(s string)         { b.buf = append(b.buf, s...) }
func (b *stackBuilder) AppendByte(c byte)            { b.buf = append(b.buf, c) }
func (b *stackBuilder) WriteQuoted(s string)         { b.buf = b.d.QuoteTo(b.buf, s) }
func (b *stackBuilder) Dialector() dialect.Dialector { return b.d }
func (b *stackBuilder) Clause(name string) Interface { return b.clauses[name] }
func (b *stackBuilder) AddVar(v any) {
	b.buf = b.d.BindVarTo(b.buf, len(b.vars)+1)
	b.vars = append(b.vars, v)
}

func TestMySQLInsertIgnore(t *testing.T) {
	b := newStackBuilder(mysql.Open("dsn")).
		add(Insert{Table: "users", Columns: []string{"name"}},
			OnConflict{DoNothing: true})
	got, _ := b.build()
	want := "INSERT IGNORE INTO `users` (`name`)"
	if got != want {
		t.Errorf("SQL = %q, want %q", got, want)
	}
}

func TestMySQLOnDuplicateKeyUpdate(t *testing.T) {
	b := newStackBuilder(mysql.Open("dsn")).
		add(Insert{Table: "users", Columns: []string{"email", "name"}},
			OnConflict{Columns: []string{"email"}, UpdateColumns: []string{"name"}})
	got, _ := b.build()
	want := "INSERT INTO `users` (`email`, `name`) ON DUPLICATE KEY UPDATE `name` = VALUES(`name`)"
	if got != want {
		t.Errorf("SQL = %q, want %q", got, want)
	}
}

func TestSQLServerPagination(t *testing.T) {
	t.Run("limit only", func(t *testing.T) {
		b := newStackBuilder(sqlserver.Open("dsn")).add(Limit{N: 10})
		got, vars := b.build()
		want := "ORDER BY (SELECT NULL) OFFSET @p1 ROWS FETCH NEXT @p2 ROWS ONLY"
		if got != want {
			t.Errorf("SQL = %q, want %q", got, want)
		}
		if len(vars) != 2 || vars[0] != 0 || vars[1] != 10 {
			t.Errorf("vars = %v", vars)
		}
	})
	t.Run("limit and offset", func(t *testing.T) {
		b := newStackBuilder(sqlserver.Open("dsn")).add(Limit{N: 10}, Offset{N: 20})
		got, vars := b.build()
		want := "ORDER BY (SELECT NULL) OFFSET @p1 ROWS FETCH NEXT @p2 ROWS ONLY"
		if got != want {
			t.Errorf("SQL = %q, want %q", got, want)
		}
		if len(vars) != 2 || vars[0] != 20 || vars[1] != 10 {
			t.Errorf("vars = %v", vars)
		}
	})
	t.Run("no order clause", func(t *testing.T) {
		b := newStackBuilder(sqlserver.Open("dsn")).add(Limit{N: 5})
		got, _ := b.build()
		if got != "ORDER BY (SELECT NULL) OFFSET @p1 ROWS FETCH NEXT @p2 ROWS ONLY" {
			t.Errorf("SQL = %q", got)
		}
	})
	t.Run("order by fallback", func(t *testing.T) {
		b := newStackBuilder(sqlserver.Open("dsn")).add(OrderBy{}, Limit{N: 5})
		got, _ := b.build()
		if got != "ORDER BY (SELECT NULL) OFFSET @p1 ROWS FETCH NEXT @p2 ROWS ONLY" {
			t.Errorf("SQL = %q", got)
		}
	})
}

func TestOraclePagination(t *testing.T) {
	b := newStackBuilder(oracle.Open("dsn")).add(Limit{N: 10}, Offset{N: 20})
	got, vars := b.build()
	want := "OFFSET :1 ROWS FETCH NEXT :2 ROWS ONLY"
	if got != want {
		t.Errorf("SQL = %q, want %q", got, want)
	}
	if len(vars) != 2 || vars[0] != 20 || vars[1] != 10 {
		t.Errorf("vars = %v", vars)
	}
}

func TestSQLServerQuotingInClauses(t *testing.T) {
	b := newStackBuilder(sqlserver.Open("dsn")).add(From{Table: "dbo.users"})
	got, _ := b.build()
	if got != "FROM [dbo].[users]" {
		t.Errorf("SQL = %q", got)
	}
}
