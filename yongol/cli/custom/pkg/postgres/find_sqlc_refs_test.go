//ff:func feature=postgres type=test control=sequence
//ff:what findSQLCRefs — $N·@x·sqlc.embed를 원문 순으로 모으고, 잘못된 sqlc.* 호출은 진단만 하며, embed는 미사용으로 등록하는지
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestFindSQLCRefs(t *testing.T) {
	// offsets: $1 [7,9) @a [11,13) sqlc.foo(x) [15,26) sqlc.embed(t) [28,41)
	sql := "SELECT $1, @a, sqlc.foo(x), sqlc.embed(t), 'sqlc.arg(no)' FROM t"
	qf := &queryFile{sourceFile: testFile(t, sql), embeds: map[int]bool{}, headers: map[int]bool{}}
	refs := findSQLCRefs(qf)
	want := []sqlcRef{
		{style: schema.ParamPositional, start: 7, end: 9, number: 1},
		{style: schema.ParamAt, start: 11, end: 13, name: "a"},
		{embed: true, start: 28, end: 41, name: "t", ident: "t"},
	}
	if !slices.Equal(refs, want) {
		t.Errorf("refs:\n%+v\nwant\n%+v", refs, want)
	}
	if taken, ok := qf.embeds[28]; !ok || taken || len(qf.embeds) != 1 {
		t.Errorf("embeds = %v, want map[28:false]", qf.embeds)
	}
	wantDiags := []string{"1:16 MOP-007 unknown function sqlc.foo: sqlc knows sqlc.arg, sqlc.narg, sqlc.slice and sqlc.embed"}
	if d := diagLines(qf.diags); !slices.Equal(d, wantDiags) {
		t.Errorf("diags:\n%q\nwant\n%q", d, wantDiags)
	}
}
