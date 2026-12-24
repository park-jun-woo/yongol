//ff:func feature=postgres type=test control=sequence
//ff:what sourceFile.resultLast — ARRAY[1, 2]의 대괄호 안 ","에서 결과 항목이 끊기지 않는다(회귀)
package postgres

import "testing"

func TestSourceFileResultLastArray(t *testing.T) {
	qf, stmts := testQueryFile(t, "-- name: A :one\nSELECT ARRAY[1, 2] AS a, b FROM t;")
	q, ok := convertQuery(qf, stmts[0], "")
	if !ok || len(q.Stmt.Columns) != 2 || q.Stmt.Columns[0].Expr != "ARRAY[1, 2]" || q.Stmt.Columns[0].Alias != "a" {
		t.Fatalf("columns = %+v", q.Stmt.Columns)
	}
}
