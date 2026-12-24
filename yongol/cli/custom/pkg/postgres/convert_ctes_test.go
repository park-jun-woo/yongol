//ff:func feature=postgres type=test control=sequence
//ff:what convertCTEs — WITH 멤버마다 이름·이름 위치·본문 첫 토큰 위치의 문장을 만들고, MERGE 멤버는 진단하고 뺀다, WITH 없음은 nil
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestConvertCTEs(t *testing.T) {
	sql := "WITH a AS (SELECT x FROM t),\n" +
		"  m AS (MERGE INTO t USING s ON true WHEN MATCHED THEN DELETE RETURNING *),\n" +
		"  b (c) AS MATERIALIZED ( /* c */ INSERT INTO u VALUES (1) RETURNING id)\n" +
		"SELECT 1;\n"
	qf, stmts := testQueryFile(t, sql)
	got := convertCTEs(qf, stmts[0].Stmt.GetSelectStmt().WithClause)
	if len(got) != 2 {
		t.Fatalf("got %d members: %+v", len(got), got)
	}
	a, b := got[0], got[1]
	if a.Name != "a" || a.Pos != (diagnostic.Pos{File: "t.sql", Line: 1, Col: 6}) || a.Stmt.Pos != (diagnostic.Pos{File: "t.sql", Line: 1, Col: 12}) ||
		a.Stmt.Kind != schema.StmtSelect || len(a.Stmt.From) != 1 || a.Stmt.From[0].Name != "t" || len(a.Stmt.Columns) != 1 || a.Stmt.Columns[0].Expr != "x" {
		t.Errorf("a = %+v", a)
	}
	if b.Name != "b" || b.Pos != (diagnostic.Pos{File: "t.sql", Line: 3, Col: 3}) || b.Stmt.Pos != (diagnostic.Pos{File: "t.sql", Line: 3, Col: 35}) ||
		b.Stmt.Kind != schema.StmtInsert || b.Stmt.Target == nil || b.Stmt.Target.Name != "u" || len(b.Stmt.Columns) != 1 || b.Stmt.Columns[0].Expr != "id" {
		t.Errorf("b = %+v", b)
	}
	wantDiags := []string{"2:3 MOP-006 unsupported WITH member MergeStmt: only SELECT, INSERT, UPDATE and DELETE are modelled"}
	if got := diagLines(qf.diags); !slices.Equal(got, wantDiags) {
		t.Errorf("diags = %q, want %q", got, wantDiags)
	}
	if got := convertCTEs(qf, nil); got != nil {
		t.Errorf("no WITH: got %+v, want nil", got)
	}
}
