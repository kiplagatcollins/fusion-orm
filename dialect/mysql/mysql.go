// Package mysql implements the fusion-orm Dialector for MySQL using the
// go-sql-driver/mysql driver (registered as "mysql").
package mysql

import (
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"

	"github.com/kiplagatcollins/fusion-orm/dialect"
	"github.com/kiplagatcollins/fusion-orm/dialect/feature"
)

// driverName is the database/sql driver registered by go-sql-driver/mysql.
const driverName = "mysql"

// Dialector implements dialect.Dialector for MySQL.
type Dialector struct {
	dialect.BaseDialect
	dsn  string
	conn string
	err  error
}

// Open returns a Dialector that will open dsn. The DSN is normalized so
// time.Time values scan correctly (parseTime=true) and timestamps use UTC
// unless the DSN already names a location.
func Open(dsn string) dialect.Dialector {
	d := &Dialector{BaseDialect: dialect.NewBaseDialect('`'), dsn: dsn}
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		// Defer the parse failure to Initialize so Open still returns a
		// usable value (Open reports it with the dialector name).
		d.err = err
		return d
	}
	cfg.ParseTime = true
	if cfg.Loc == nil {
		cfg.Loc = time.UTC
	}
	d.conn = cfg.FormatDSN()
	return d
}

// Name implements dialect.Dialector.
func (d *Dialector) Name() dialect.Name { return dialect.MySQL }

// Features declares MySQL's capabilities.
func (d *Dialector) Features() feature.Feature {
	return feature.CTE |
		feature.WithValues |
		feature.InsertOnDuplicateKey |
		feature.InsertIgnore |
		feature.InsertMultiRow |
		feature.TableNotExists |
		feature.SelectExists |
		feature.AutoIncrement |
		feature.CompositeIn |
		feature.RowValues |
		feature.FKDefaultOnAction |
		feature.Savepoint |
		feature.InformationSchema |
		feature.MySQLTypes
}

// Initialize opens the underlying database/sql pool.
func (d *Dialector) Initialize() (*sql.DB, error) {
	if d.err != nil {
		return nil, d.err
	}
	dsn := d.conn
	if dsn == "" {
		dsn = d.dsn
	}
	return sql.Open(driverName, dsn)
}

// BindVarTo renders the "?" placeholder.
func (d *Dialector) BindVarTo(b []byte, _ int) []byte {
	return d.BindVarToQuestion(b, 1)
}

// AppendString renders a MySQL string literal. MySQL treats backslash as an
// escape character by default, so it must be doubled in addition to quote
// doubling; skipping it would let "\'" break out of the literal.
func (d *Dialector) AppendString(b []byte, s string) []byte {
	if strings.IndexByte(s, 0) >= 0 {
		return dialect.AppendError(b, dialect.ErrStringNUL)
	}
	b = append(b, '\'')
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '\'':
			b = append(b, '\'', '\'')
		case '\\':
			b = append(b, '\\', '\\')
		default:
			b = append(b, c)
		}
	}
	b = append(b, '\'')
	return b
}

// AppendJSON renders a JSON document as a backslash-escaped MySQL string.
func (d *Dialector) AppendJSON(b []byte, jsonb []byte) []byte {
	b = append(b, '\'')
	for i := 0; i < len(jsonb); i++ {
		switch c := jsonb[i]; c {
		case '\'':
			b = append(b, '\'', '\'')
		case '\\':
			b = append(b, '\\', '\\')
		case 0:
			// JSON never contains raw NUL bytes unescaped.
		default:
			b = append(b, c)
		}
	}
	b = append(b, '\'')
	return b
}

// AppendBytes renders MySQL's 0x... hex literal.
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

// AppendTime renders a UTC timestamp literal without a timezone offset
// (MySQL DATETIME does not accept one).
func (d *Dialector) AppendTime(b []byte, tm time.Time) []byte {
	b = append(b, '\'')
	b = tm.UTC().AppendFormat(b, "2006-01-02 15:04:05.999999")
	b = append(b, '\'')
	return b
}

// TableExistsQuery implements dialect.CatalogQueries.
func (d *Dialector) TableExistsQuery() string {
	return `SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = ? AND table_schema = DATABASE())`
}

// ColumnsQuery implements dialect.CatalogQueries.
func (d *Dialector) ColumnsQuery() string {
	return `SELECT column_name, data_type, is_nullable FROM information_schema.columns WHERE table_name = ? AND table_schema = DATABASE() ORDER BY ordinal_position`
}

// Translate maps MySQL error numbers onto the shared sentinels.
func (d *Dialector) Translate(err error) error {
	var mysqlErr *mysql.MySQLError
	if !errors.As(err, &mysqlErr) {
		return err
	}
	var sentinel error
	switch mysqlErr.Number {
	case 1022, 1062: // ER_DUP_KEY, ER_DUP_ENTRY
		sentinel = dialect.ErrDuplicatedKey
	case 1451, 1452: // ER_ROW_IS_REFERENCED_2, ER_NO_REFERENCED_ROW_2
		sentinel = dialect.ErrForeignKeyViolated
	case 3819: // ER_CHECK_CONSTRAINT_VIOLATED
		sentinel = dialect.ErrCheckConstraintViolated
	}
	if sentinel == nil {
		return err
	}
	return fmt.Errorf("%w: %w", sentinel, err)
}
