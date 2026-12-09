package gaussdb

import (
	"errors"
	"testing"

	pq "gitcode.com/opengauss/openGauss-connector-go-pq"

	"github.com/kiplagatcollins/fusion-orm/dialect"
	"github.com/kiplagatcollins/fusion-orm/dialect/feature"
)

func TestNameAndFeatures(t *testing.T) {
	d := Open("host=localhost port=5432 user=u dbname=db")
	if d.Name() != dialect.GaussDB {
		t.Fatalf("Name() = %s", d.Name())
	}
	f := d.Features()
	for _, flag := range []feature.Feature{feature.Returning, feature.InsertReturning, feature.DollarPlaceholder} {
		if !f.Has(flag) {
			t.Errorf("missing feature %s", flag.Name())
		}
	}
	if got := string(d.BindVarTo(nil, 2)); got != "$2" {
		t.Errorf("BindVarTo = %q", got)
	}
	if got := string(d.QuoteTo(nil, "users")); got != `"users"` {
		t.Errorf("QuoteTo = %q", got)
	}
}

func TestTranslate(t *testing.T) {
	d := Open("dsn")
	translator, ok := d.(dialect.ErrorTranslator)
	if !ok {
		t.Fatal("no ErrorTranslator")
	}
	cases := []struct {
		code string
		want error
	}{
		{"23505", dialect.ErrDuplicatedKey},
		{"23503", dialect.ErrForeignKeyViolated},
		{"23514", dialect.ErrCheckConstraintViolated},
	}
	for _, tc := range cases {
		got := translator.Translate(&pq.Error{Code: pq.ErrorCode(tc.code)})
		if !errors.Is(got, tc.want) {
			t.Errorf("Translate(%s) = %v, want %v", tc.code, got, tc.want)
		}
	}
}
