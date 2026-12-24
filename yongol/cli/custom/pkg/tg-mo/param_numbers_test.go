//ff:func feature=tgmo type=test control=sequence
//ff:what paramNumbers — 매개변수면 그 번호, IN 목록이면 매개변수 항목 번호들(상수 항목은 뺌), 열·nil이면 없음
package tgmo

import (
	"slices"
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestParamNumbers(t *testing.T) {
	tree, err := pg.Parse("SELECT 1 FROM t WHERE a IN ($1, 5, $3) AND b = $2 AND c = d")
	if err != nil {
		t.Fatal(err)
	}
	args := tree.GetStmts()[0].GetStmt().GetSelectStmt().GetWhereClause().GetBoolExpr().GetArgs()
	if got := paramNumbers(args[0].GetAExpr().GetRexpr()); !slices.Equal(got, []int{1, 3}) {
		t.Errorf("list: %v", got)
	}
	if got := paramNumbers(args[1].GetAExpr().GetRexpr()); !slices.Equal(got, []int{2}) {
		t.Errorf("param: %v", got)
	}
	if got := paramNumbers(args[2].GetAExpr().GetRexpr()); got != nil {
		t.Errorf("column: %v", got)
	}
	if got := paramNumbers(nil); got != nil {
		t.Errorf("nil: %v", got)
	}
}
