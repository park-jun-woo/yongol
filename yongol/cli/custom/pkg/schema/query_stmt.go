//ff:type feature=schema type=model
//ff:what QueryStmt — 쿼리의 주 문장 또는 WITH 멤버 하나(종류·대상·FROM·WHERE·LIMIT·결과 열)
package schema

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// QueryStmt is one SELECT / INSERT / UPDATE / DELETE: a query's main
// statement or one WITH member. For a set operation (UNION, INTERSECT,
// EXCEPT) From, Where and Columns describe the leftmost SELECT, which
// names the result columns; Limit is the whole operation's.
type QueryStmt struct {
	Kind   StatementKind
	Pos    diagnostic.Pos // first token
	Target *TableRef      // INSERT INTO / UPDATE / DELETE FROM table; nil for SELECT
	From   []TableRef     // FROM and JOIN tables (UPDATE ... FROM, DELETE ... USING); subqueries and functions not listed
	SetOp  string         // "union", "intersect" or "except" for a set operation; "" otherwise
	Values bool           // SELECT is a VALUES list
	Where  bool           // has a WHERE clause
	Limit  bool           // SELECT has LIMIT or FETCH FIRST

	// Columns is the result: the SELECT list or the RETURNING list.
	Columns []ResultColumn
}
