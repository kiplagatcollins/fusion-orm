// Package sqlserver implements the fusion-orm Dialector for Microsoft SQL
// Server using the go-mssqldb driver (registered as "sqlserver").
package sqlserver

import (
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/microsoft/go-mssqldb"

	"github.com/kiplagatcollins/fusion-orm/dialect"
	"github.com/kiplagatcollins/fusion-orm/dialect/feature"
)

// driverName is the database/sql driver registered by go-mssqldb.
const driverName = "sqlserver"

// Dialector implements dialect.Dialector for SQL Server.
type Dialector struct {
	dialect.BaseDialect
	dsn string
}

// Open returns a Dialector that will open dsn.
func Open(dsn string) dialect.Dialector {
	return &Dialector{
		BaseDialect: dialect.NewBaseDialect('"'),
		dsn:         dsn,
	}
}

// Name implements dialect.Dialector.
func (d *Dialector) Name() dialect.Name { return dialect.SQLServer }

// Features declares SQL Server's capabilities. Savepoints use T-SQL's
// SAVE TRANSACTION syntax rather than the standard statements, so the
// Savepoint flag stays unset and nested transactions report unsupported.
func (d *Dialector) Features() feature.Feature {
	return feature.CTE |
		feature.WithValues |
		feature.OffsetFetch |
		feature.OffsetFetchOrderBy |
		feature.SelectExists |
		feature.Output |
		feature.InsertMultiRow |
		feature.Identity |
		feature.TableIdentity |
		feature.FKDefaultOnAction |
		feature.InformationSchema |
		feature.MSSQLTypes
}

// Initialize opens the underlying database/sql pool.
func (d *Dialector) Initialize() (*sql.DB, error) {
	return sql.Open(driverName, d.dsn)
}

// IdentQuote returns '[' for SQL Server's bracket identifiers.
func (d *Dialector) IdentQuote() byte { return '[' }

// QuoteTo quotes identifiers with brackets, where "]" is escaped as "]]".
func (d *Dialector) QuoteTo(b []byte, ident string) []byte {
	return dialect.AppendBracketIdent(b, ident)
}

// BindVarTo renders "@pN". go-mssqldb does not accept "?" placeholders; its
// positional parameter syntax is @p1, @p2, ... mapped in argument order.
func (d *Dialector) BindVarTo(b []byte, index int) []byte {
	return d.BindVarToAtP(b, index)
}

// AppendBool renders 1/0; T-SQL has no TRUE/FALSE literals.
func (d *Dialector) AppendBool(b []byte, v bool) []byte {
	if v {
		return append(b, '1')
	}
	return append(b, '0')
}

// AppendBytes renders SQL Server's 0x... binary literal.
func (d *Dialector) AppendBytes(b []byte, bs []byte) []byte {
	if bs == nil {
		return d.AppendNull(b)
	}
	b = append(b, '0', 'x')
	s := len(b)
	b = append(b, make([]byte, hex.EncodedLen(len(bs)))...)
	hex.Encode(b[s:], bs)
	return b
}

// AppendTime renders an ISO 8601 UTC literal accepted by DATETIME2.
func (d *Dialector) AppendTime(b []byte, tm time.Time) []byte {
	b = append(b, '\'')
	b = tm.UTC().AppendFormat(b, "2006-01-02T15:04:05.999999")
	b = append(b, '\'')
	return b
}

// TableExistsQuery implements dialect.CatalogQueries.
func (d *Dialector) TableExistsQuery() string {
	return `SELECT CASE WHEN EXISTS (SELECT 1 FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_NAME = @p1 AND TABLE_SCHEMA = SCHEMA_NAME()) THEN 1 ELSE 0 END`
}

// ColumnsQuery implements dialect.CatalogQueries.
func (d *Dialector) ColumnsQuery() string {
	return `SELECT COLUMN_NAME, DATA_TYPE, IS_NULLABLE FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_NAME = @p1 AND TABLE_SCHEMA = SCHEMA_NAME() ORDER BY ORDINAL_POSITION`
}

// Translate maps SQL Server error numbers onto the shared sentinels.
func (d *Dialector) Translate(err error) error {
	var mssqlErr mssql.Error
	if !errors.As(err, &mssqlErr) {
		return err
	}
	var sentinel error
	switch mssqlErr.Number {
	case 2601, 2627: // duplicate index/key
		sentinel = dialect.ErrDuplicatedKey
	case 547: // foreign key or check constraint
		sentinel = dialect.ErrForeignKeyViolated
	}
	if sentinel == nil {
		return err
	}
	return fmt.Errorf("%w: %w", sentinel, err)
}
