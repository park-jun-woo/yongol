//ff:type feature=schema type=model
//ff:what StatementKind — 쿼리 문장 종류(select, insert, update, delete)
package schema

// StatementKind is the kind of a query statement.
type StatementKind string

// The statement kinds a query may be.
const (
	StmtSelect StatementKind = "select" // SELECT, VALUES, set operations
	StmtInsert StatementKind = "insert"
	StmtUpdate StatementKind = "update"
	StmtDelete StatementKind = "delete"
)
