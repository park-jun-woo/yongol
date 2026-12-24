// Code generated from codes.yaml by diagnostic.GenerateCodes. DO NOT EDIT.

package schema

// Diagnostic codes, generated from codes.yaml: the single source of each
// code's summary, legacy names, explanation and examples (yongl <ssot> codes,
// yongl explain <code>). The level follows the kind letter (CodeLevel).
const (
	CodeRead                   = "PGP-001" // DDL database folder (dbs/<name>/) or one of its *.sql files is missing, not a directory, or not readable
	CodeSyntax                 = "PGP-002" // DDL *.sql file is rejected by PostgreSQL's parser (pg_query scan/parse error); the whole file is skipped
	CodeUnsupportedStatement   = "PGP-003" // DDL *.sql file holds a statement other than CREATE TABLE, ALTER TABLE ... ADD, CREATE INDEX or INSERT
	CodeUnsupportedClause      = "PGP-004" // DDL statement uses a clause the model cannot hold (INHERITS, PARTITION BY, WITH (...), COLLATE, ...)
	CodeUnknownAnnotation      = "PGP-005" // DDL annotation comment uses an @tag outside the yongol vocabulary (@nullable, @rename, @cast, ...)
	CodeAnnotationArgs         = "PGP-006" // DDL annotation argument is not key=value, given twice, missing, not taken by the tag, or @rename to= is not the name
	CodeMisplacedAnnotation    = "PGP-007" // DDL annotation is on an element its tag cannot annotate (e.g. @sentinel on a column, any tag on an index)
	CodeOrphanAnnotation       = "PGP-008" // DDL annotation comment has no element to attach to (it stands directly above ")" or at the end of the file)
	CodeUnknownTable           = "PGV-001" // DDL ALTER TABLE, CREATE INDEX or INSERT targets a table no CREATE TABLE in the database folder defines
	CodeUnknownColumn          = "PGV-002" // DDL PRIMARY KEY, FOREIGN KEY, index or enum CHECK names a column its own table does not have
	CodeDuplicateTable         = "PGV-003" // DDL table is created by two CREATE TABLE statements in one database folder
	CodeDuplicateColumn        = "PGV-004" // DDL column name is defined twice in one table (CREATE TABLE or ALTER TABLE ... ADD COLUMN)
	CodeDuplicatePrimaryKey    = "PGV-005" // DDL table declares more than one PRIMARY KEY
	CodeSeveralDatabases       = "PGV-006" // yongol/dbs/ holds more than one database folder; yongl gen generates one database for now
	CodeInsertNoSentinel       = "PGV-007" // DDL top-level INSERT has no `-- @sentinel` annotation
	CodeSentinelNoConflict     = "PGV-008" // DDL @sentinel INSERT has no ON CONFLICT DO NOTHING, so applying the DDL twice fails
	CodeColumnNullability      = "PGV-009" // DDL column is neither NOT NULL nor marked `-- @nullable` (foreign key columns included)
	CodeZeroDefaultNoRow       = "PGV-010" // DDL foreign key column has DEFAULT 0 but the referenced table has no INSERT of the row 0 it points at
	CodeDataMigrationMissing   = "PGV-011" // DDL `@data_migration file=` names a file that does not exist (relative to the database folder)
	CodeSQLCPackage            = "PGV-012" // dbs/<name>/sqlc.yaml sql[].gen.go.sql_package is not pgx/v5; yongl gen requires it
	CodeSQLCMissing            = "PGV-013" // dbs/<name>/ has model queries (models/<featureId>/*.sql) but no sqlc.yaml, so yongl gen generates no query code for them
	CodeSensitiveName          = "PGL-001" // DDL column name looks sensitive (password, token, ssn, ...) but is marked neither `-- @sensitive` nor `-- @nosensitive`
	CodeSQLCSchema             = "PGL-002" // dbs/<name>/sqlc.yaml schema does not include ".", so sqlc does not read the DDL of the database folder
	CodeSQLCQueries            = "PGL-003" // dbs/<name>/sqlc.yaml queries does not cover a models/<featureId> folder, so sqlc generates no code for its queries
	CodeQueryRead              = "MOP-001" // models folder, a models/<featureId>/ folder or one of its *.sql files is missing, not a directory, or not readable
	CodeQuerySyntax            = "MOP-002" // sqlc model query file is rejected by PostgreSQL's parser (pg_query scan/parse error); the whole file is skipped
	CodeQueryNoName            = "MOP-003" // sqlc model query statement has no `-- name: <Name> :<kind>` comment above it, so sqlc skips it
	CodeQueryName              = "MOP-004" // sqlc model query name comment is malformed, not read by sqlc, a second one, or followed by no statement
	CodeQueryUnknownCmd        = "MOP-005" // sqlc model query kind after the name (e.g. :first) is not one of the ten kinds sqlc knows
	CodeQueryUnsupported       = "MOP-006" // sqlc model query file holds a statement or WITH member other than SELECT, INSERT, UPDATE or DELETE
	CodeQueryParam             = "MOP-007" // sqlc model query calls an unknown sqlc.* function, with a bad argument, or sqlc.embed outside a SELECT/RETURNING list
	CodeQueryNoSemicolon       = "MOP-008" // sqlc model query file's last statement is not terminated by ";" (sqlc rejects it)
	CodeQueryUnsupportedClause = "MOP-009" // sqlc model query names a table with a database qualifier (db.schema.table)
	CodeQueryRootFile          = "MOP-010" // sqlc model query file (.sql) sits directly in models/, not in a models/<featureId>/ folder
	CodeQueryNestedDir         = "MOP-011" // folder inside models/<featureId>/; sqlc model query files go exactly one level down, models/<featureId>/*.sql
	CodeQueryStrayFile         = "MOP-012" // models folder or a models/<featureId>/ folder contains a file that is neither a .sql query file nor an ignored .md note
	CodeQueryDuplicate         = "MOV-001" // sqlc model query name is used by two queries (across all feature folders and all databases)
	CodeQueryNoWhere           = "MOV-002" // sqlc model query is an UPDATE or DELETE without WHERE, so it changes every row of the table
	CodeQueryNameCase          = "MOV-003" // sqlc model query name is not PascalCase (starts with a lower-case letter or "_", or holds "_")
	CodeQueryExecRows          = "MOV-004" // sqlc model query of kind :exec returns rows (a top-level SELECT, or RETURNING) that :exec throws away
	CodeQueryTimeText          = "MOV-005" // sqlc model query writes a time value cast to text (NOW()::TEXT, CAST(CURRENT_TIMESTAMP AS TEXT), ...) into a column
	CodeQueryPositional        = "MOV-006" // sqlc model query uses a positional parameter ($1, $2, ...) instead of a named one
	CodeQueryNoLimit           = "MOL-001" // sqlc model SELECT query of kind :many has no LIMIT and no `-- +no-pagination` marker, so it may return every row
)
