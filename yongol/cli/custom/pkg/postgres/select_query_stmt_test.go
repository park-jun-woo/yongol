//ff:func feature=postgres type=test control=sequence
//ff:what selectQueryStmt — 집합 연산은 맨 왼쪽 SELECT의 FROM·WHERE·결과 열과 전체의 LIMIT을, VALUES는 Values를 적는다
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestSelectQueryStmt(t *testing.T) {
	sql := "SELECT a, b FROM t JOIN u ON true WHERE a > 0 UNION SELECT c, d FROM v LIMIT 3;\n" +
		"VALUES (1), (2);\n" +
		"SELECT 1 FROM w INTERSECT SELECT 2;\n"
	qf, stmts := testQueryFile(t, sql)

	got := selectQueryStmt(qf, stmts[0].Stmt.GetSelectStmt())
	if got.Kind != schema.StmtSelect || got.SetOp != "union" || !got.Where || !got.Limit || got.Values || got.Target != nil {
		t.Errorf("union: %+v", got)
	}
	if len(got.From) != 2 || got.From[0].Name != "t" || got.From[1].Name != "u" {
		t.Errorf("union from = %+v", got.From)
	}
	if len(got.Columns) != 2 || got.Columns[0].Expr != "a" || got.Columns[1].Expr != "b" {
		t.Errorf("union columns = %+v", got.Columns)
	}

	got = selectQueryStmt(qf, stmts[1].Stmt.GetSelectStmt())
	if got.Kind != schema.StmtSelect || !got.Values || got.SetOp != "" || got.Where || got.Limit || len(got.From) != 0 || len(got.Columns) != 0 {
		t.Errorf("values: %+v", got)
	}

	got = selectQueryStmt(qf, stmts[2].Stmt.GetSelectStmt())
	if got.SetOp != "intersect" || got.Where || got.Limit || len(got.From) != 1 || got.From[0].Name != "w" || len(got.Columns) != 1 || got.Columns[0].Expr != "1" {
		t.Errorf("intersect: %+v", got)
	}
}
