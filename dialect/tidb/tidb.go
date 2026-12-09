// Package tidb implements the fusion-orm Dialector for TiDB. TiDB speaks the
// MySQL wire protocol and SQL dialect, so it reuses the MySQL dialector and
// only narrows the declared feature set.
package tidb

import (
	"github.com/kiplagatcollins/fusion-orm/dialect"
	"github.com/kiplagatcollins/fusion-orm/dialect/feature"
	"github.com/kiplagatcollins/fusion-orm/dialect/mysql"
)

// Dialector implements dialect.Dialector for TiDB.
type Dialector struct {
	dialect.Dialector
}

// Open returns a Dialector that will open dsn through the MySQL driver.
func Open(dsn string) dialect.Dialector {
	return &Dialector{Dialector: mysql.Open(dsn)}
}

// Name implements dialect.Dialector.
func (d *Dialector) Name() dialect.Name { return dialect.TiDB }

// Features declares TiDB's capabilities. TiDB has no UPDATE/DELETE ORDER BY
// LIMIT support, so those flags are removed from the MySQL baseline.
func (d *Dialector) Features() feature.Feature {
	return d.Dialector.Features().Remove(feature.UpdateOrderLimit | feature.DeleteOrderLimit)
}

// Translate forwards to the underlying MySQL error translator.
func (d *Dialector) Translate(err error) error {
	if t, ok := d.Dialector.(dialect.ErrorTranslator); ok {
		return t.Translate(err)
	}
	return err
}
