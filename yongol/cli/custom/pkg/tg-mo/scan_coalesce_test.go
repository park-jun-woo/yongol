//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what sqlScan.scanCoalesce — 인자 중 열 참조가 꼭 하나면 매개변수 인자들을 그 열에 묶고, 열이 없거나 둘이면 안 묶음
package tgmo

import (
	"slices"
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestSqlScanScanCoalesce(t *testing.T) {
	for expr, want := range map[string][]paramUse{
		"COALESCE($1, t.a)":     {{Number: 1, Qual: "t", Column: "a"}},
		"COALESCE($1, a, $2)":   {{Number: 1, Column: "a"}, {Number: 2, Column: "a"}},
		"COALESCE($1, 0)":       nil,
		"COALESCE($1, a, b)":    nil,
		"COALESCE(a, b, $1, 0)": nil,
	} {
		tree, err := pg.Parse("SELECT " + expr + " FROM t")
		if err != nil {
			t.Fatalf("%s: %v", expr, err)
		}
		s := &sqlScan{}
		s.scanCoalesce(tree.GetStmts()[0].GetStmt().GetSelectStmt().GetTargetList()[0].GetResTarget().GetVal().GetCoalesceExpr())
		if !slices.Equal(s.Uses, want) {
			t.Errorf("%s: %+v", expr, s.Uses)
		}
	}
}
