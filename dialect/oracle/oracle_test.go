package oracle

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/sijms/go-ora/v2/network"

	"github.com/kiplagatcollins/fusion-orm/dialect"
	"github.com/kiplagatcollins/fusion-orm/dialect/feature"
)

func TestNameAndFeatures(t *testing.T) {
	d := Open("oracle://u:p@localhost:1521/svc")
	if d.Name() != dialect.Oracle {
		t.Fatalf("Name() = %s", d.Name())
	}
	f := d.Features()
	for _, flag := range []feature.Feature{
		feature.OffsetFetch, feature.GeneratedIdentity, feature.OracleTypes,
	} {
		if !f.Has(flag) {
			t.Errorf("missing feature %s", flag.Name())
		}
	}
	if f.Has(feature.Savepoint) {
		t.Error("Oracle lacks RELEASE SAVEPOINT; flag must stay off")
	}
	if f.Has(feature.InformationSchema) {
		t.Error("Oracle has no information_schema")
	}
}

func TestQuotingAndBinds(t *testing.T) {
	d := Open("dsn")
	if got := string(d.QuoteTo(nil, "app.users")); got != `"app"."users"` {
		t.Errorf("QuoteTo = %q", got)
	}
	if got := string(d.BindVarTo(nil, 7)); got != ":7" {
		t.Errorf("BindVarTo = %q", got)
	}
}

func TestAppenders(t *testing.T) {
	d := Open("dsn")
	if got := string(d.AppendBool(nil, true)); got != "1" {
		t.Errorf("AppendBool(true) = %q", got)
	}
	if got := string(d.AppendBytes(nil, []byte{0xca, 0xfe})); got != "hextoraw('cafe')" {
		t.Errorf("AppendBytes = %q", got)
	}
	tm := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if got := string(d.AppendTime(nil, tm)); got != "TIMESTAMP '2026-01-02 03:04:05'" {
		t.Errorf("AppendTime = %q", got)
	}
	if got := string(d.AppendString(nil, "it's")); got != "'it''s'" {
		t.Errorf("AppendString = %q", got)
	}
}

func TestTranslate(t *testing.T) {
	d := Open("dsn")
	translator := d.(dialect.ErrorTranslator)
	cases := []struct {
		code int
		want error
	}{
		{1, dialect.ErrDuplicatedKey},
		{2290, dialect.ErrCheckConstraintViolated},
		{2291, dialect.ErrForeignKeyViolated},
		{2292, dialect.ErrForeignKeyViolated},
	}
	for _, tc := range cases {
		got := translator.Translate(&network.OracleError{ErrCode: tc.code})
		if !errors.Is(got, tc.want) {
			t.Errorf("Translate(%d) = %v, want %v", tc.code, got, tc.want)
		}
	}
}

func TestCatalogQueries(t *testing.T) {
	d := Open("dsn").(*Dialector)
	if !strings.Contains(d.TableExistsQuery(), "USER_TABLES") {
		t.Errorf("TableExistsQuery = %q", d.TableExistsQuery())
	}
	if !strings.Contains(d.ColumnsQuery(), "USER_TAB_COLUMNS") {
		t.Errorf("ColumnsQuery = %q", d.ColumnsQuery())
	}
}
