//ff:type feature=schema type=model
//ff:what Table — 한 테이블의 DDL 전체(정의·키·인덱스·CHECK·INSERT·주석 표시)를 DB 중립으로 담는다
package schema

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Table is everything one database's DDL says about one table: its
// CREATE TABLE plus every later statement that adds to it (in PostgreSQL:
// ALTER TABLE ... ADD, CREATE INDEX, INSERT), from any file, and the yongol
// annotations attached to it. A table is identified by (database, Schema,
// Name); the database is the container that holds the []Table.
type Table struct {
	Schema string         // namespace; the dialect's default when the DDL does not qualify the name (PostgreSQL: "public")
	Name   string         // as the database folds it (PostgreSQL: unquoted → lower case)
	Pos    diagnostic.Pos // first token of the CREATE TABLE statement

	Columns     []Column // definition order: CREATE TABLE, then added columns in source order
	PrimaryKey  []string // column names in key order; empty if none
	ForeignKeys []ForeignKey
	Indexes     []Index // UNIQUE constraints and CREATE [UNIQUE] INDEX, in source order
	Checks      []Check
	Inserts     []Insert // top-level INSERT statements into this table, in source order

	// Table annotations: a `-- @tag` comment on its own line(s) directly
	// above CREATE TABLE, or trailing a line of the statement outside any column.
	Archived         bool   // @archived
	FuncManaged      bool   // @func-managed
	AllowDestructive bool   // @allow_destructive
	RenameFrom       string // @rename from=<old>: previous table name
	DataMigration    string // @data_migration file=<path>: sidecar SQL path as written
}
