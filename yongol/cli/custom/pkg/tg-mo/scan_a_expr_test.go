//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what sqlScan.scanAExpr — 비교·IN·LIKE·ILIKE는 양쪽 어느 쪽이든 열에 묶고, 산술·ANY·BETWEEN은 안 묶음
package tgmo

import (
	"slices"
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestSqlScanScanAExpr(t *testing.T) {
	for expr, want := range map[string][]paramUse{
		"a = $1":              {{Number: 1, Column: "a"}},
		"$1 <> t.a":           {{Number: 1, Qual: "t", Column: "a"}},
		"a >= $2":             {{Number: 2, Column: "a"}},
		"a IN ($1, $2)":       {{Number: 1, Column: "a"}, {Number: 2, Column: "a"}},
		"a LIKE $1":           {{Number: 1, Column: "a"}},
		"a ILIKE $1":          {{Number: 1, Column: "a"}},
		"a + $1":              nil,
		"a = ANY($1)":         nil,
		"a BETWEEN $1 AND $2": nil,
		"a = b":               nil,
		"$1 = $2":             nil,
	} {
		tree, err := pg.Parse("SELECT 1 FROM t WHERE " + expr)
		if err != nil {
			t.Fatalf("%s: %v", expr, err)
		}
		s := &sqlScan{}
		s.scanAExpr(tree.GetStmts()[0].GetStmt().GetSelectStmt().GetWhereClause().GetAExpr())
		if !slices.Equal(s.Uses, want) {
			t.Errorf("%s: %+v", expr, s.Uses)
		}
	}
}
