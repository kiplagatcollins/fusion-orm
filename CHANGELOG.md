# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.5.1] - 2026-12-10

Fixes found by running the behavior suite against live MySQL, MariaDB, TiDB,
SQL Server, GaussDB, and Oracle servers.

### Fixed

- `Create` now populates autoincrement primary keys on MySQL and TiDB by
  capturing `LastInsertId`; SQL Server uses `OUTPUT INSERTED.<pk>` and Oracle
  uses `RETURNING <pk> INTO :n`. The id was previously read from a statement
  value that was never written, so models came back with a zero key.
- SQL Server renders `@pN` placeholders (go-mssqldb rejects `?`), including
  its catalog queries, and `Explain`/`ToSQL` interpolates them.
- TiDB forwards MySQL's `CatalogQueries`, so `HasTable`/`ColumnTypes` no
  longer fall back to PostgreSQL's `current_schema()`.
- GaussDB no longer advertises `InsertOnConflict`; openGauss rejects
  `ON CONFLICT`, so the capability is skipped instead of emitting invalid
  SQL.
- MySQL emits `CURRENT_TIMESTAMP(6)` for a `DATETIME(6)` default, fixing
  error 1067.
- Plain strings map to sized `VARCHAR(255)` / `NVARCHAR(255)` /
  `VARCHAR2(255)` instead of `TEXT` / `NVARCHAR(MAX)` / `CLOB`, so unique
  indexes can be created (MySQL error 1170, SQL Server max types, Oracle
  ORA-02327).
- Oracle emits one `INSERT` per row (no multi-row `VALUES`) and coerces
  driver-scanned `NUMBER` join keys back to the model's integer type,
  fixing many-to-many preloads.
- Internal primary-key conditions and orderings are rendered through the
  dialect's identifier quoting, so Oracle's quoted lowercase columns match.
- SQL Server maps a portable `TIMESTAMP` (including soft-delete columns) to
  `DATETIME2`; `TIMESTAMP` there is rowversion.
- `backfillFromReturning` checks `rows.Err()`, so errors surfaced during key
  retrieval are no longer swallowed.

### Added

- `feature.InsertMultiRow` marks dialects that accept multi-row `VALUES`;
  Oracle falls back to single-row inserts.

## [0.5.0] - 2026-12-09

### Added

- **Five new dialects** alongside SQLite and PostgreSQL:
  - `dialect/mysql` — go-sql-driver/mysql, backtick quoting, MySQL
    backslash-aware string/JSON escaping, `0x...` byte literals,
    `ON DUPLICATE KEY UPDATE`, `INSERT IGNORE`, `information_schema`
    introspection, and duplicate/FK/check error translation.
  - `dialect/tidb` — MySQL-compatible dialect with TiDB's narrower feature
    set (no `UPDATE`/`DELETE` `ORDER BY ... LIMIT`).
  - `dialect/sqlserver` — go-mssqldb, `[bracket]` quoting (with `]]`
    escaping), `OFFSET ... FETCH` pagination with the required
    `ORDER BY (SELECT NULL)` fallback, `IDENTITY` columns, and error-number
    translation.
  - `dialect/gaussdb` — openGauss-connector-go-pq, reusing the PostgreSQL
    SQL surface and translating libpq SQLSTATE codes.
  - `dialect/oracle` — sijms/go-ora/v2, `:n` binds, `TIMESTAMP`/`hextoraw`
    literals, identity columns, `USER_*` catalog introspection, and
    ORA-code translation.
- `dialect.CatalogQueries`: an optional dialector interface supplying the
  catalog introspection queries the migrator needs, so dialects are no
  longer tied to PostgreSQL's `current_schema()`/`$1` shape.
- `feature.MySQLTypes`, `feature.MSSQLTypes`, `feature.OracleTypes`, and
  `feature.OffsetFetchOrderBy` flags.
- `dialect.AppendBracketIdent` for SQL Server identifiers and
  `BindVarToColon`/`BindVarToAtP` bind helpers.
- `Explain` interpolates Oracle-style `:n` placeholders for `ToSQL` output.
- Env-gated integration coverage for the new drivers
  (`FUSION_TEST_MYSQL_DSN`, `FUSION_TEST_TIDB_DSN`,
  `FUSION_TEST_MSSQL_DSN`, `FUSION_TEST_GAUSSDB_DSN`,
  `FUSION_TEST_ORACLE_DSN`).

### Changed

- The migrator renders migration-table and catalog placeholders through the
  dialector, maps native column types per dialect family, emits
  dialect-specific identity syntax, and only adds `IF NOT EXISTS` to
  `CREATE INDEX` on dialects that support it. The lock table is probed with
  `HasTable` because Oracle and SQL Server reject `CREATE TABLE IF NOT
  EXISTS`.
- `clause.Limit`/`clause.Offset` render `OFFSET ... FETCH` on dialects with
  `feature.OffsetFetch` (SQL Server, Oracle).
- `clause.OnConflict` renders `ON DUPLICATE KEY UPDATE ... VALUES(col)` on
  MySQL-family dialects, and `clause.Insert` renders `INSERT IGNORE` for
  `DO NOTHING` upserts.

## [0.4.0] - 2026-11-26

### Fixed

- **Composite primary keys no longer bind, order, or paginate by the first
  key column alone** (audit groups D/Q):
  - Scalar id conditions (`First`/`Find`/`Take`/`Last`/`Delete(&m{}, 42)`) on
    a composite-key model return `ErrInvalidValue` instead of matching every
    row sharing `PKs[0]`. Single-key behavior is unchanged.
  - `Save` matches updates on the full key tuple (`a = ? AND b = ?`) and
    inserts when any key field is zero; `FirstOrCreate` treats a row as
    persisted only when the whole tuple is set.
  - `First`/`Last` order by the full key tuple, making results deterministic
    when the first key column ties.
  - `FindInBatches` paginates composite keys with row-value keyset
    comparison (`(a, b) > (?, ?) ORDER BY a, b`), gated on the new
    `feature.RowValues` flag (declared by the SQLite and PostgreSQL
    dialects); dialects without it get a clear unsupported-feature error.
  - SQLite `LastInsertID` backfill no longer overwrites client-assigned
    composite key fields with the rowid.
  - Relation inference fails loudly instead of guessing: belongs-to onto a
    composite-key table requires an explicit `references` column;
    has-one/has-many/many2many on a composite-key side are rejected at
    parse time (single-column relations onto composite tables via explicit
    tags keep working).

### Performance

- `Statement` is embedded by value in `DB`: every chain hop costs one
  allocation instead of two.
- The 16 canonical clause names live in an inline slot array + presence
  bitmask; the `Clauses` map and `Order` slice now exist only for custom
  (plugin) clause names. `AddClause`/`RemoveClause`/`Clause` and `clone` are
  allocation-free for standard clauses (`Count` no longer allocates to
  strip ORDER BY).
- Association callbacks bail out immediately for models with no relations,
  and no longer format a discarded error when `Dest` is nil
  (`Update` had been paying ~6 allocs/op on this path).
- `logger.Tracer` (optional interface implemented by both built-in
  loggers): the query path checks `WouldTrace` before allocating the trace
  closure, so gated loggers pay nothing per statement.
- `BuildClauses` reuses the previous build's buffer on rebuilds.
- Measured (benchcmp, in-memory SQLite, interleaved n=10): allocation
  geomean 97/op vs bun 126 (+29%) and gorm 249 (+155%). Per-op vs v0.3.1:
  Update 46→28, Delete 30→19, Count 31→24, Pluck 57→45, Create 46→37,
  First 57→49, Preload 294→273, Batch100 814→809. Time geomean leads bun
  by ~8% and gorm by ~47% on this run.

### Added

- `feature.RowValues` dialect flag (SQLite, PostgreSQL).

## [0.3.1] - 2026-11-23

### Performance (allocation-reduction pass)
- Single-row Create is no longer wrapped in a synthetic BEGIN/COMMIT when the
  write is provably one statement (no relations, no hooks, no multi-chunk
  batch) — halves the common-case write path.
- Scan loop: amortized slice growth (`appendOne`) replaces
  `reflect.Append`+`Set` (one slice header per row); `time.Time` values scan
  via typed assignment instead of boxing through `reflect.ValueOf`; RETURNING
  integer ids scan typed rather than through `any`.
- Per-row hot paths: insert SQL built directly (no intermediate
  `clause.Values`/`Expression`), timestamps set with typed assignment, hook
  presence checked via a precomputed flag (no per-row `MethodByName`
  reflection), `ON CONFLICT` targets carry no `strings.Split` per build.
- Chain/finisher paths use copy-on-append condition slices, a shared
  `COUNT(*)` select, `Statement.SkipTimestamps` instead of a sync.Map
  setting, and schema lookup by `reflect.Type` without instantiating a
  throwaway model. Callback execution bookkeeping uses an indexed slice
  instead of a map.
- Measured (in-memory SQLite, interleaved A/B/C runs): fusion geomean now
  leads bun by ~8% and gorm by ~28% across 11 operations; allocs/op down
  30-97% per operation (Pluck 2067→57, FindAll 9798→4797, Create 86→46).

## [0.3.0] - 2026-11-21

### Added

- `AutoMigrate` creates many-to-many junction tables as two-column,
  composite-primary-key tables (GORM #7365/#7006 class).
- `clause.OnConflict.UpdateAll` upserts every non-primary-key column with the
  primary key as the conflict target.
- Audit of the 450-issue gorm backlog: `docs/AUDIT.md` (classes A–Q, verdicts
  with `file:line` evidence) plus a promoted 18-test regression suite and the
  fix-phase design record
  (`docs/superpowers/specs/2026-11-21-audit-fixes-design.md`).

### Changed

- Explicit `index:`/`unique:` tag values render as `<name>_<table>` in
  `CREATE INDEX`, so two tables can declare the same index name; generated
  default names are unchanged (GORM #7346 class).
- `Save` on a slice dispatches element-wise by primary key (insert new rows,
  update rows with a set PK) instead of inserting everything (GORM #7540).
- Creating an association child whose primary key is set updates the existing
  row instead of inserting a duplicate (GORM #6119).
- `Row()` on a build error returns a failing sentinel row instead of `nil`
  (which panicked in `Scan`); the build error surfaces on the chain node's
  `Error` (GORM #7575).
- `OnConflict` renders a targetless `ON CONFLICT` without parentheses and
  never emits `ON CONFLICT ()` or a dangling `DO UPDATE SET`.

### Fixed

- Transaction finalizers (commit/rollback) run after errors and panics, so
  implicit transactions are always released (GORM #7897/#7908/#7459).
- The `ErrMissingWhereClause` guard now runs before soft-delete rewriting —
  global soft deletes error instead of updating every row (GORM #6338);
  the soft-delete filter is ANDed across OR groups (GORM #6998/#5652) and
  filters inline relation joins (GORM #7385).
- `clause.Or` renders `OR` with correct precedence/parenthesization; map
  conditions produce stable, key-sorted SQL (GORM #5652/#7351).
- `Count` strips `ORDER BY` before executing (GORM #7516).
- Many-to-many append skips already-linked pairs (GORM #5579).
- Prepared-statement cache: statements handed to callers are refcounted and
  can no longer be closed under them by concurrent eviction (GORM #7831);
  `preparedPool` forwards `Ping` (GORM #6181); `AutoMigrate` invalidates
  cached statements after DDL (GORM #7255).
- Errors raised inside `Scopes` propagate to the finisher chain
  (GORM #6283).
- Composite-primary-key tables no longer emit two `PRIMARY KEY` clauses in
  `CREATE TABLE`.

## [0.2.0] - 2026-11-21

### Added

- gorm-parity base models: `fusion.Model` (autoincrement `uint64` ID) and
  `fusion.UUIDModel` (UUIDv7 ID generated at create time), both with
  `CreatedAt`/`UpdatedAt` and soft-delete `DeletedAt`.
- `type:uuid` column type: native `uuid` on PostgreSQL, `TEXT` on SQLite.

## [0.1.1] - 2026-11-21

### Fixed

- `AutoMigrate` now preserves non-constant column defaults (e.g.
  `fusion:"default:CURRENT_TIMESTAMP"`) when adding columns to existing tables
  on dialects that reject them in `ALTER TABLE ADD COLUMN` (SQLite), by
  rebuilding the table with the full desired schema and copying rows across.

## [0.1.0] - 2026-11-18

### Added

- Core session layer, dialect framework, and cached schema reflection.
- Clause builders, statement registry, scanning engine, and CRUD callbacks.
- Batched `Preload`, inline `Joins`, association API, and association callbacks.
- `G[T]` generics facade, soft delete, prepared statements, error translation,
  migrations, and query hooks.
- README, runnable examples, error-path tests, and CI with vet/lint/race/bench.

### Changed

- Dialect-specific behavior is selected through named feature flags; no
  dialect-name string comparisons remain in library code.
