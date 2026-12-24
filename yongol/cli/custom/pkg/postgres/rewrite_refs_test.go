//ff:func feature=postgres type=test control=sequence
//ff:what rewriteRefs — 이름 매개변수·$N은 $1로, sqlc.embed(t)는 t.*로 같은 길이로 덮고 줄바꿈과 나머지 원문은 두는지
package postgres

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestRewriteRefs(t *testing.T) {
	sql := "SELECT sqlc.embed(t), @a,\n sqlc.arg(\nb), $12 FROM t"
	refs := []sqlcRef{
		{embed: true, start: 7, end: 20, name: "t", ident: "t"},
		{style: schema.ParamAt, start: 22, end: 24, name: "a"},
		{style: schema.ParamArg, start: 27, end: 39, name: "b", ident: "b"},
		{style: schema.ParamPositional, start: 41, end: 44, number: 12},
	}
	want := "SELECT t.*" + strings.Repeat(" ", 10) + ", $1,\n $1" + strings.Repeat(" ", 7) + "\n  , $1  FROM t"
	got := rewriteRefs(sql, refs)
	if got != want {
		t.Errorf("rewriteRefs:\n%q\nwant\n%q", got, want)
	}
	if len(got) != len(sql) {
		t.Errorf("length changed: %d -> %d", len(sql), len(got))
	}
	if got := rewriteRefs("SELECT 1", nil); got != "SELECT 1" {
		t.Errorf("no refs: %q", got)
	}
}
