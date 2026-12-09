package mysql

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"

	"github.com/kiplagatcollins/fusion-orm/dialect"
	"github.com/kiplagatcollins/fusion-orm/dialect/feature"
)

func TestNameAndFeatures(t *testing.T) {
	d := Open("user:pass@tcp(localhost:3306)/db")
	if d.Name() != dialect.MySQL {
		t.Fatalf("Name() = %s", d.Name())
	}
	f := d.Features()
	for _, flag := range []feature.Feature{
		feature.InsertOnDuplicateKey, feature.InsertIgnore, feature.Savepoint,
		feature.InformationSchema, feature.MySQLTypes,
	} {
		if !f.Has(flag) {
			t.Errorf("missing feature %s", flag.Name())
		}
	}
	for _, flag := range []feature.Feature{feature.Returning, feature.DeleteReturning} {
		if f.Has(flag) {
			t.Errorf("unexpected feature %s", flag.Name())
		}
	}
}

func TestQuotingAndBinds(t *testing.T) {
	d := Open("dsn")
	if got := string(d.QuoteTo(nil, "db.users.name")); got != "`db`.`users`.`name`" {
		t.Errorf("QuoteTo = %q", got)
	}
	if got := string(d.QuoteTo(nil, "users.*")); got != "`users`.*" {
		t.Errorf("QuoteTo star = %q", got)
	}
	if got := string(d.BindVarTo(nil, 3)); got != "?" {
		t.Errorf("BindVarTo = %q", got)
	}
}

func TestAppendStringEscapesBackslashAndQuote(t *testing.T) {
	d := Open("dsn")
	got := string(d.AppendString(nil, `a\'b`))
	want := `'a\\''b'`
	if got != want {
		t.Errorf("AppendString = %q, want %q", got, want)
	}
	if got := string(d.AppendString(nil, "plain")); got != "'plain'" {
		t.Errorf("AppendString plain = %q", got)
	}
	if got := string(d.AppendString(nil, "a\x00b")); !strings.Contains(got, "?!") {
		t.Errorf("NUL not rejected: %q", got)
	}
}

func TestAppendJSONEscapesBackslash(t *testing.T) {
	d := Open("dsn")
	got := string(d.AppendJSON(nil, []byte(`{"path":"a\\b"}`)))
	if !strings.Contains(got, `a\\\\b`) {
		t.Errorf("backslash not doubled: %q", got)
	}
}

func TestAppendBytesAndTime(t *testing.T) {
	d := Open("dsn")
	if got := string(d.AppendBytes(nil, []byte{0xde, 0xad})); got != "0xdead" {
		t.Errorf("AppendBytes = %q", got)
	}
	if got := string(d.AppendBytes(nil, nil)); got != "NULL" {
		t.Errorf("AppendBytes(nil) = %q", got)
	}
	tm := time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("x", 3600))
	if got := string(d.AppendTime(nil, tm)); got != "'2026-01-02 02:04:05'" {
		t.Errorf("AppendTime = %q", got)
	}
}

func TestTranslate(t *testing.T) {
	d := Open("dsn")
	translator, ok := d.(dialect.ErrorTranslator)
	if !ok {
		t.Fatal("no ErrorTranslator")
	}
	cases := []struct {
		number uint16
		want   error
	}{
		{1062, dialect.ErrDuplicatedKey},
		{1451, dialect.ErrForeignKeyViolated},
		{3819, dialect.ErrCheckConstraintViolated},
	}
	for _, tc := range cases {
		got := translator.Translate(&mysql.MySQLError{Number: tc.number})
		if !errors.Is(got, tc.want) {
			t.Errorf("Translate(%d) = %v, want %v", tc.number, got, tc.want)
		}
	}
	other := errors.New("boom")
	if got := translator.Translate(other); got != other {
		t.Errorf("Translate passthrough = %v", got)
	}
}

func TestOpenNormalizesParseTime(t *testing.T) {
	d := Open("user:pass@tcp(localhost:3306)/db")
	raw, ok := d.(*Dialector)
	if !ok {
		t.Fatal("Open did not return *Dialector")
	}
	if raw.err != nil {
		t.Fatalf("parse error: %v", raw.err)
	}
	if !strings.Contains(raw.conn, "parseTime=true") {
		t.Errorf("connection string = %q", raw.conn)
	}
}

func TestOpenBadDSNReportedByInitialize(t *testing.T) {
	d := Open("::not a dsn::")
	if _, err := d.Initialize(); err == nil {
		t.Fatal("Initialize succeeded, want parse error")
	}
}

func TestCatalogQueries(t *testing.T) {
	d := Open("dsn").(*Dialector)
	if !strings.Contains(d.TableExistsQuery(), "DATABASE()") {
		t.Errorf("TableExistsQuery = %q", d.TableExistsQuery())
	}
	if !strings.Contains(d.ColumnsQuery(), "information_schema.columns") {
		t.Errorf("ColumnsQuery = %q", d.ColumnsQuery())
	}
}
