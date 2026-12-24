//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what convertTableElts — 열·제약 요소만 원문 순서대로 돌려주고, 버린 요소(LIKE)는 진단만, 빈 목록은 nil
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestConvertTableElts(t *testing.T) {
	f, raw := testStmt(t, "CREATE TABLE t (a int, LIKE src, b text, UNIQUE (b))")
	tbl := &schema.Table{Name: "t"}
	elems := convertTableElts(f, tbl, raw.Stmt.GetCreateStmt().TableElts, 0)
	whats := make([]string, 0, len(elems))
	for _, e := range elems {
		whats = append(whats, e.what)
	}
	if want := []string{"column a", "column b", "table constraint"}; !slices.Equal(whats, want) {
		t.Errorf("elements = %q, want %q", whats, want)
	}
	if elems[1].index != 1 || elems[1].start != 33 {
		t.Errorf("column b element = %+v, want index 1 start 33", elems[1])
	}
	if len(tbl.Columns) != 2 || len(tbl.Indexes) != 1 {
		t.Errorf("table = %+v", tbl)
	}
	if len(f.diags) != 1 || f.diags[0].Message != "TableLikeClause in CREATE TABLE t is not supported" || f.diags[0].Col != 1 {
		t.Errorf("diags = %+v", f.diags)
	}

	if got := convertTableElts(f, &schema.Table{Name: "e"}, nil, 0); got != nil {
		t.Errorf("empty element list = %+v, want nil", got)
	}
}
