//ff:func feature=postgres type=test control=sequence
//ff:what applyAnnotations — 검사 실패는 검사 진단만, 대상 없음은 PGP-008, 대상 종류가 틀리면 PGP-007, 맞으면 적용한다
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestApplyAnnotations(t *testing.T) {
	f := testFile(t, "-- @a @b @c @d\n-- @e")
	tbl := &schema.Table{Name: "t", Columns: []schema.Column{{Name: "a"}}}
	col := element{kind: elemColumn, table: tbl, index: 0, what: "column a"}
	none := map[string]string{}
	applyAnnotations(f, col, true, []annotation{
		{tag: "nope", args: none, offset: 3},                                  // unknown tag: only the check diagnostic
		{tag: "sentinel", args: none, offset: 6},                              // INSERT-only tag on a column
		{tag: "nullable", args: none, offset: 9},                              // applied
		{tag: "cast", args: map[string]string{"using": "a::int"}, offset: 12}, // applied
	})
	if c := tbl.Columns[0]; !c.Nullable || c.CastUsing != "a::int" {
		t.Errorf("column = %+v", c)
	}
	applyAnnotations(f, element{}, false, []annotation{{tag: "nullable", args: none, offset: 18}})
	want := []string{
		"1:4 PGP-005 unknown annotation @nope",
		"1:7 PGP-007 @sentinel cannot annotate column a",
		"2:4 PGP-008 @nullable annotates nothing: put it at the end of the line it annotates or on the line directly above it",
	}
	if d := diagLines(f.diags); !slices.Equal(d, want) {
		t.Errorf("diags:\n%q\nwant\n%q", d, want)
	}
}
