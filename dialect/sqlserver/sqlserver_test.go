package sqlserver

import (
	"errors"
	"strings"
	"testing"
	"time"

	mssql "github.com/microsoft/go-mssqldb"

	"github.com/kiplagatcollins/fusion-orm/dialect"
	"github.com/kiplagatcollins/fusion-orm/dialect/feature"
)

func TestNameAndFeatures(t *testing.T) {
	d := Open("sqlserver://u:p@localhost:1433?database=db")
	if d.Name() != dialect.SQLServer {
		t.Fatalf("Name() = %s", d.Name())
	}
	f := d.Features()
	for _, flag := range []feature.Feature{
		feature.OffsetFetch, feature.OffsetFetchOrderBy, feature.Identity,
		feature.InformationSchema, feature.MSSQLTypes,
	} {
		if !f.Has(flag) {
			t.Errorf("missing feature %s", flag.Name())
		}
	}
	if f.Has(feature.Savepoint) {
		t.Error("SQL Server savepoints use non-standard syntax; flag must stay off")
	}
}

func TestBracketQuoting(t *testing.T) {
	d := Open("dsn")
	cases := map[string]string{
		"users":          "[users]",
		"dbo.users":      "[dbo].[users]",
		"users.*":        "[users].*",
		"we]ird":         "[we]]ird]",
		"":               "[]",
		"dbo.we]ird.col": "[dbo].[we]]ird].[col]",
	}
	for in, want := range cases {
		if got := string(d.QuoteTo(nil, in)); got != want {
			t.Errorf("QuoteTo(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAppenders(t *testing.T) {
	d := Open("dsn")
	if got := string(d.BindVarTo(nil, 4)); got != "@p4" {
		t.Errorf("BindVarTo = %q", got)
	}
	if got := string(d.AppendBool(nil, true)); got != "1" {
		t.Errorf("AppendBool(true) = %q", got)
	}
	if got := string(d.AppendBool(nil, false)); got != "0" {
		t.Errorf("AppendBool(false) = %q", got)
	}
	if got := string(d.AppendBytes(nil, []byte{0xbe, 0xef})); got != "0xbeef" {
		t.Errorf("AppendBytes = %q", got)
	}
	tm := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if got := string(d.AppendTime(nil, tm)); got != "'2026-01-02T03:04:05'" {
		t.Errorf("AppendTime = %q", got)
	}
	if got := string(d.AppendString(nil, "O'Brien")); got != "'O''Brien'" {
		t.Errorf("AppendString = %q", got)
	}
}

func TestTranslate(t *testing.T) {
	d := Open("dsn")
	translator := d.(dialect.ErrorTranslator)
	cases := []struct {
		number int32
		want   error
	}{
		{2601, dialect.ErrDuplicatedKey},
		{2627, dialect.ErrDuplicatedKey},
		{547, dialect.ErrForeignKeyViolated},
	}
	for _, tc := range cases {
		got := translator.Translate(mssql.Error{Number: tc.number})
		if !errors.Is(got, tc.want) {
			t.Errorf("Translate(%d) = %v, want %v", tc.number, got, tc.want)
		}
	}
	if got := translator.Translate(errors.New("boom")); got == nil || got.Error() != "boom" {
		t.Errorf("passthrough = %v", got)
	}
}

func TestCatalogQueries(t *testing.T) {
	d := Open("dsn").(*Dialector)
	if got := d.TableExistsQuery(); got == "" || !strings.Contains(got, "SCHEMA_NAME()") {
		t.Errorf("TableExistsQuery = %q", got)
	}
	if got := d.ColumnsQuery(); got == "" || !strings.Contains(got, "ORDINAL_POSITION") {
		t.Errorf("ColumnsQuery = %q", got)
	}
}
