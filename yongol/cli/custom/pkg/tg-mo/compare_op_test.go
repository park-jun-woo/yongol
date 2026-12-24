//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what compareOp — =, <>, !=, <, >, <=, >=만 비교로 보고 산술·스키마 한정 연산자·빈 이름은 아님
package tgmo

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestCompareOp(t *testing.T) {
	for expr, want := range map[string]bool{
		"a = b": true, "a <> b": true, "a != b": true, "a < b": true, "a > b": true, "a <= b": true, "a >= b": true,
		"a + b": false, "a || b": false, "a OPERATOR(pg_catalog.=) b": false,
	} {
		tree, err := pg.Parse("SELECT " + expr)
		if err != nil {
			t.Fatalf("%s: %v", expr, err)
		}
		name := tree.GetStmts()[0].GetStmt().GetSelectStmt().GetTargetList()[0].GetResTarget().GetVal().GetAExpr().GetName()
		if got := compareOp(name); got != want {
			t.Errorf("%s: %v", expr, got)
		}
	}
	if compareOp(nil) {
		t.Error("nil: true")
	}
}
