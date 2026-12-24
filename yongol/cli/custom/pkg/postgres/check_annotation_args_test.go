//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what checkAnnotationArgs — 모르는 인자(이름순)와 빠지거나 빈 필수 인자를 @ 위치에 PGP-006로 진단하고 문제가 없을 때만 true
package postgres

import (
	"slices"
	"testing"
)

func TestCheckAnnotationArgs(t *testing.T) {
	spec := tagSpec{targets: []elemKind{elemColumn}, required: []string{"from", "into"}, optional: []string{"to"}}
	cases := []struct {
		name  string
		args  map[string]string
		ok    bool
		diags []string
	}{
		{"required only", map[string]string{"from": "a", "into": "b"}, true, []string{}},
		{"required and optional", map[string]string{"from": "a", "into": "b", "to": "c"}, true, []string{}},
		{"unknown arguments in name order", map[string]string{"from": "a", "into": "b", "zeta": "1", "alpha": "2"}, false, []string{
			"1:4 PGP-006 @t takes no argument alpha",
			"1:4 PGP-006 @t takes no argument zeta",
		}},
		{"missing and empty required", map[string]string{"into": ""}, false, []string{
			"1:4 PGP-006 @t requires from=<value>",
			"1:4 PGP-006 @t requires into=<value>",
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := testFile(t, "-- @t")
			ok := checkAnnotationArgs(f, annotation{tag: "t", args: c.args, offset: 3}, spec)
			if d := diagLines(f.diags); ok != c.ok || !slices.Equal(d, c.diags) {
				t.Errorf("got (%v, %q) want (%v, %q)", ok, d, c.ok, c.diags)
			}
		})
	}
}
