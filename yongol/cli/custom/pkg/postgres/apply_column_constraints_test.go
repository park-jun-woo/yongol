//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what applyColumnConstraints — 열 제약을 차례로 적용하고, DEFAULT 식은 다음 제약 앞에서(마지막이면 열 끝에서) 끊는다
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestApplyColumnConstraints(t *testing.T) {
	f, raw := testStmt(t, "CREATE TABLE t (a text DEFAULT 'x' NOT NULL UNIQUE, b int DEFAULT 1 + 2, c int)")
	tbl := &schema.Table{Name: "t"}
	for i, n := range raw.Stmt.GetCreateStmt().TableElts {
		cd := n.GetColumnDef()
		tbl.Columns = append(tbl.Columns, schema.Column{Name: cd.Colname})
		applyColumnConstraints(f, tbl, i, cd.Constraints)
	}
	want := []schema.Column{
		{Name: "a", HasDefault: true, Default: "'x'", NotNull: true},
		{Name: "b", HasDefault: true, Default: "1 + 2"},
		{Name: "c"},
	}
	if !slices.Equal(tbl.Columns, want) {
		t.Errorf("columns = %+v, want %+v", tbl.Columns, want)
	}
	if len(tbl.Indexes) != 1 || tbl.Indexes[0].Parts[0].Column != "a" || !tbl.Indexes[0].Unique {
		t.Errorf("indexes = %+v, want one UNIQUE on a", tbl.Indexes)
	}
	if len(f.diags) != 0 {
		t.Errorf("diags = %v", f.diags)
	}
}
