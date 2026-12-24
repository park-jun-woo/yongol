//ff:type feature=schema type=model
//ff:what Query — sqlc 쿼리 하나의 파싱 결과(이름·결과 종류·출처 feature 폴더·원문·주석·매개변수·테이블 참조·WITH·주 문장)
package schema

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Query is one sqlc query: a `-- name: <Name> :<cmd>` comment and the one
// statement it names. It holds what the source says, nothing derived:
// no model name, no Go types, no match against the DDL tables. Where it
// came from is Pos.File and Feature.
type Query struct {
	Name string         // as written in the name comment
	Cmd  QueryCmd       // result kind after the name (":one" → CmdOne)
	Pos  diagnostic.Pos // the name comment

	// Feature is the feature folder the query file sits in
	// (dbs/<db>/models/<Feature>/x.sql), as written: whether it names a feature of
	// the catalog is a cross check. "" for a file parsed on its own.
	Feature string

	// SQL is the statement as written, from its first token to its last
	// (the terminating ";" excluded), sqlc syntax (@x, sqlc.arg(x), ...)
	// and inner comments kept.
	SQL string

	// Comments are the other comments of the query, in source order: those
	// between the previous statement's ";" and the statement, and those
	// inside it. Markers ("--", "/* */") are kept.
	Comments []Comment

	Params []QueryParam // every parameter occurrence in source order, anywhere in the statement
	Tables []TableRef   // every table reference in source order, anywhere in the statement (CTE names included)
	With   []CTE        // WITH members in order
	Stmt   QueryStmt    // the main statement
}
