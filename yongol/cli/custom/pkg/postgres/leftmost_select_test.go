//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what leftmostSelect — 집합 연산의 왼쪽 가지를 끝까지 따라가고, 집합 연산이 아니거나 왼쪽이 없으면 그 자신
package postgres

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestLeftmostSelect(t *testing.T) {
	cases := []struct {
		sql     string
		wantLoc int32 // location of the first result item of the leftmost SELECT
	}{
		{"SELECT 1", 7},
		{"SELECT 1 UNION SELECT 2", 7},
		{"SELECT 1 UNION SELECT 2 EXCEPT SELECT 3", 7},
		{"(SELECT 1 INTERSECT SELECT 2) UNION SELECT 3", 8},
		{"SELECT 1 UNION (SELECT 2 UNION SELECT 3)", 7},
	}
	for _, tc := range cases {
		tree, err := pg.Parse(tc.sql)
		if err != nil {
			t.Fatalf("parse %q: %v", tc.sql, err)
		}
		got := leftmostSelect(tree.Stmts[0].Stmt.GetSelectStmt())
		if got.Op != pg.SetOperation_SETOP_NONE || len(got.TargetList) != 1 || got.TargetList[0].GetResTarget().Location != tc.wantLoc {
			t.Errorf("leftmostSelect(%q) = %+v", tc.sql, got)
		}
	}
	// A set operation without a left branch stops at itself.
	odd := &pg.SelectStmt{Op: pg.SetOperation_SETOP_UNION}
	if got := leftmostSelect(odd); got != odd {
		t.Errorf("no Larg: got %p, want %p", got, odd)
	}
}
