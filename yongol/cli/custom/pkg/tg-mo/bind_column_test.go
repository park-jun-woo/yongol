//ff:func feature=tgmo type=test control=sequence
//ff:what sqlScan.bindColumn — 열 참조 쪽에 다른 쪽 매개변수(IN 목록 포함)를 한정어와 함께 묶고, 열 참조가 아니면 안 묶음
package tgmo

import (
	"slices"
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestSqlScanBindColumn(t *testing.T) {
	tree, err := pg.Parse("SELECT 1 FROM t WHERE t.a = $2 AND b IN ($1, $3)")
	if err != nil {
		t.Fatal(err)
	}
	args := tree.GetStmts()[0].GetStmt().GetSelectStmt().GetWhereClause().GetBoolExpr().GetArgs()
	eq, in := args[0].GetAExpr(), args[1].GetAExpr()
	s := &sqlScan{}
	s.bindColumn(eq.GetLexpr(), eq.GetRexpr())
	s.bindColumn(in.GetLexpr(), in.GetRexpr())
	want := []paramUse{{Number: 2, Qual: "t", Column: "a"}, {Number: 1, Column: "b"}, {Number: 3, Column: "b"}}
	if !slices.Equal(s.Uses, want) {
		t.Fatalf("uses: %+v", s.Uses)
	}
	s = &sqlScan{}
	s.bindColumn(eq.GetRexpr(), eq.GetLexpr())
	s.bindColumn(nil, eq.GetRexpr())
	if s.Uses != nil {
		t.Fatalf("not a column: %+v", s.Uses)
	}
}
