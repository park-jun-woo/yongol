//ff:func feature=postgres type=test-helper control=sequence
//ff:what testWhereExpr — 시험용: 식 문자열을 SELECT … WHERE로 파싱해 그 식 AST를 돌려준다
package postgres

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

// testWhereExpr parses expr as the WHERE clause of a SELECT and returns
// its raw expression node.
func testWhereExpr(t *testing.T, expr string) *pg.Node {
	t.Helper()
	tree, err := pg.Parse("SELECT 1 WHERE " + expr)
	if err != nil {
		t.Fatalf("parse %q: %v", expr, err)
	}
	return tree.Stmts[0].Stmt.GetSelectStmt().GetWhereClause()
}
