// Package oracle implements the fusion-orm Dialector for Oracle Database
// using the pure-Go go-ora driver (registered as "oracle").
package oracle

import (
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	_ "github.com/sijms/go-ora/v2" // registers the "oracle" driver
	"github.com/sijms/go-ora/v2/network"

	"github.com/kiplagatcollins/fusion-orm/dialect"
	"github.com/kiplagatcollins/fusion-orm/dialect/feature"
)

// driverName is the database/sql driver registered by go-ora.
const driverName = "oracle"

// Dialector implements dialect.Dialector for Oracle Database.
type Dialector struct {
	dialect.BaseDialect
	dsn string
}

// Open returns a Dialector that will open dsn (for example
// "oracle://user:pass@host:1521/service").
func Open(dsn string) dialect.Dialector {
	return &Dialector{
		BaseDialect: dialect.NewBaseDialect('"'),
		dsn:         dsn,
	}
}

// Name implements dialect.Dialector.
func (d *Dialector) Name() dialect.Name { return dialect.Oracle }

// Features declares Oracle's capabilities. Oracle has no standard RELEASE
// SAVEPOINT statement, so the Savepoint flag stays unset and nested
// transactions report unsupported.
func (d *Dialector) Features() feature.Feature {
	return feature.CTE |
		feature.OffsetFetch |
		feature.SelectExists |
		feature.CompositeIn |
		feature.GeneratedIdentity |
		feature.ReturningInto |
		feature.FKDefaultOnAction |
		feature.OracleTypes
}

// Initialize opens the underlying database/sql pool.
func (d *Dialector) Initialize() (*sql.DB, error) {
	return sql.Open(driverName, d.dsn)
}

// BindVarTo renders ":n" placeholders.
func (d *Dialector) BindVarTo(b []byte, index int) []byte {
	return d.BindVarToColon(b, index)
}

// AppendBool renders 1/0; Oracle has no SQL boolean literal before 23c.
func (d *Dialector) AppendBool(b []byte, v bool) []byte {
	if v {
		return append(b, '1')
	}
	return append(b, '0')
}

// AppendBytes renders Oracle's hextoraw('...') binary literal.
func (d *Dialector) AppendBytes(b []byte, bs []byte) []byte {
	if bs == nil {
		return d.AppendNull(b)
	}
	b = append(b, "hextoraw('"...)
	s := len(b)
	b = append(b, make([]byte, hex.EncodedLen(len(bs)))...)
	hex.Encode(b[s:], bs)
	b = append(b, '\'')
	b = append(b, ')')
	return b
}

// AppendTime renders an ANSI TIMESTAMP literal.
func (d *Dialector) AppendTime(b []byte, tm time.Time) []byte {
	b = append(b, "TIMESTAMP '"...)
	b = tm.UTC().AppendFormat(b, "2006-01-02 15:04:05.999999")
	b = append(b, '\'')
	return b
}

// TableExistsQuery implements dialect.CatalogQueries. Identifiers are
// quoted by the ORM, so Oracle stores them in the case we created them
// with; the lookup is therefore case-exact.
func (d *Dialector) TableExistsQuery() string {
	return `SELECT CASE WHEN EXISTS (SELECT 1 FROM USER_TABLES WHERE TABLE_NAME = :1) THEN 1 ELSE 0 END FROM dual`
}

// ColumnsQuery implements dialect.CatalogQueries. USER_TAB_COLUMNS.NULLABLE
// is 'Y'/'N', normalized here to the 'YES'/'NO' contract.
func (d *Dialector) ColumnsQuery() string {
	return `SELECT COLUMN_NAME, DATA_TYPE, CASE WHEN NULLABLE = 'Y' THEN 'YES' ELSE 'NO' END FROM USER_TAB_COLUMNS WHERE TABLE_NAME = :1 ORDER BY COLUMN_ID`
}

// Translate maps Oracle error codes onto the shared sentinels.
func (d *Dialector) Translate(err error) error {
	var oraErr *network.OracleError
	if !errors.As(err, &oraErr) {
		return err
	}
	var sentinel error
	switch oraErr.ErrCode {
	case 1: // ORA-00001: unique constraint violated
		sentinel = dialect.ErrDuplicatedKey
	case 2291, 2292: // ORA-02291/02292: foreign key violated
		sentinel = dialect.ErrForeignKeyViolated
	case 2290: // ORA-02290: check constraint violated
		sentinel = dialect.ErrCheckConstraintViolated
	}
	if sentinel == nil {
		return err
	}
	return fmt.Errorf("%w: %w", sentinel, err)
}
