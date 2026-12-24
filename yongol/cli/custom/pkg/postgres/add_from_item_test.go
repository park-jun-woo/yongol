//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what addFromItem — 테이블은 덧붙이고, JOIN은 왼쪽·오른쪽 순으로 내려가며, 하위 질의·함수는 그대로 둔다
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestAddFromItem(t *testing.T) {
	sql := "SELECT 1 FROM a, b JOIN (c JOIN d ON true) ON true, (SELECT 1 FROM z) s, f() g, LATERAL (VALUES (1)) v;"
	qf, stmts := testQueryFile(t, sql)
	items := stmts[0].Stmt.GetSelectStmt().FromClause
	cases := []struct {
		item int
		want []string // names after "prior"
	}{
		{0, []string{"prior", "a"}},
		{1, []string{"prior", "b", "c", "d"}},
		{2, []string{"prior"}},
		{3, []string{"prior"}},
		{4, []string{"prior"}},
	}
	for _, tc := range cases {
		out := addFromItem(qf.sourceFile, items[tc.item], []schema.TableRef{{Name: "prior"}})
		var names []string
		for _, r := range out {
			names = append(names, r.Name)
		}
		if !slices.Equal(names, tc.want) {
			t.Errorf("item %d: got %v, want %v", tc.item, names, tc.want)
		}
	}
}
