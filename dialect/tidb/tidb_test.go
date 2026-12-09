package tidb

import (
	"errors"
	"testing"

	"github.com/go-sql-driver/mysql"

	"github.com/kiplagatcollins/fusion-orm/dialect"
	"github.com/kiplagatcollins/fusion-orm/dialect/feature"
)

func TestNameAndFeatures(t *testing.T) {
	d := Open("user:pass@tcp(localhost:4000)/db")
	if d.Name() != dialect.TiDB {
		t.Fatalf("Name() = %s", d.Name())
	}
	f := d.Features()
	if !f.Has(feature.InsertOnDuplicateKey) {
		t.Error("TiDB should keep the MySQL upsert feature")
	}
	if f.Has(feature.UpdateOrderLimit) || f.Has(feature.DeleteOrderLimit) {
		t.Error("TiDB does not support UPDATE/DELETE ORDER BY LIMIT")
	}
	if got := string(d.QuoteTo(nil, "users")); got != "`users`" {
		t.Errorf("QuoteTo = %q", got)
	}
}

func TestTranslateForwardsToMySQL(t *testing.T) {
	d := Open("dsn")
	translator, ok := d.(dialect.ErrorTranslator)
	if !ok {
		t.Fatal("no ErrorTranslator")
	}
	if got := translator.Translate(&mysql.MySQLError{Number: 1062}); !errors.Is(got, dialect.ErrDuplicatedKey) {
		t.Errorf("Translate = %v", got)
	}
}
