//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what checkAnnotation — 어휘에 없는 태그는 PGP-005, 있는 태그는 그 tagSpec과 인자 검사 결과를 돌려준다
package postgres

import (
	"slices"
	"testing"
)

func TestCheckAnnotation(t *testing.T) {
	cases := []struct {
		name    string
		a       annotation
		ok      bool
		targets []elemKind
		diags   []string
	}{
		{"unknown tag", annotation{tag: "nulable", args: map[string]string{}, offset: 3}, false, nil, []string{
			"1:4 PGP-005 unknown annotation @nulable",
		}},
		{"known tag, good arguments", annotation{tag: "rename", args: map[string]string{"from": "old"}, offset: 3}, true, []elemKind{elemColumn, elemTable}, []string{}},
		{"known tag, bad arguments", annotation{tag: "sentinel", args: map[string]string{"x": "1"}, offset: 3}, false, []elemKind{elemInsert}, []string{
			"1:4 PGP-006 @sentinel takes no argument x",
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := testFile(t, "-- @t")
			spec, ok := checkAnnotation(f, c.a)
			if ok != c.ok || !slices.Equal(spec.targets, c.targets) {
				t.Errorf("got (%v, %v) want (%v, %v)", spec.targets, ok, c.targets, c.ok)
			}
			if d := diagLines(f.diags); !slices.Equal(d, c.diags) {
				t.Errorf("diags = %q want %q", d, c.diags)
			}
		})
	}
}
