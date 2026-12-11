// Package gaussdb implements the fusion-orm Dialector for GaussDB/openGauss.
// GaussDB is PostgreSQL wire- and SQL-compatible, so the PostgreSQL dialector
// is reused with the openGauss database/sql driver.
package gaussdb

import (
	"errors"
	"fmt"

	"github.com/kiplagatcollins/fusion-orm/dialect"
	"github.com/kiplagatcollins/fusion-orm/dialect/feature"
	"github.com/kiplagatcollins/fusion-orm/dialect/postgres"

	pq "gitcode.com/opengauss/openGauss-connector-go-pq"
)

// driverName is the database/sql driver registered by the openGauss
// connector.
const driverName = "opengauss"

// Dialector implements dialect.Dialector for GaussDB.
type Dialector struct {
	dialect.Dialector
}

// Open returns a Dialector that will open dsn through the openGauss driver.
func Open(dsn string) dialect.Dialector {
	return &Dialector{Dialector: postgres.OpenWith(dsn, driverName, dialect.GaussDB)}
}

// Features declares GaussDB's capabilities. openGauss does not implement
// PostgreSQL's ON CONFLICT clause, so the inherited InsertOnConflict flag is
// removed; claiming it produced a syntax error at runtime.
func (d *Dialector) Features() feature.Feature {
	return d.Dialector.Features().Remove(feature.InsertOnConflict)
}

// Translate maps openGauss/libpq SQLSTATE codes onto the shared sentinels.
func (d *Dialector) Translate(err error) error {
	var pqErr *pq.Error
	if !errors.As(err, &pqErr) {
		if t, ok := d.Dialector.(dialect.ErrorTranslator); ok {
			return t.Translate(err)
		}
		return err
	}
	var sentinel error
	switch string(pqErr.Code) {
	case "23505":
		sentinel = dialect.ErrDuplicatedKey
	case "23503":
		sentinel = dialect.ErrForeignKeyViolated
	case "23514":
		sentinel = dialect.ErrCheckConstraintViolated
	}
	if sentinel == nil {
		return err
	}
	return fmt.Errorf("%w: %w", sentinel, err)
}
