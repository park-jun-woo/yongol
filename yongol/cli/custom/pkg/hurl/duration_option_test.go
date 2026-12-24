//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what durationOption — 기간 값, {{식}} 대체, 잘못된 단위는 대체 없이 회복 불가, 둘 다 아니면 "expecting 'integer'"
package hurl

import "testing"

func TestDurationOption(t *testing.T) {
	cases := []struct {
		in, want, err string
		idx           int
	}{
		{"100ms # c", `1:1 duration "100ms"`, "", 5},
		{"{{delay}}", "1:1 placeholder {{delay}}@1:3 fn=false", "", 9},
		{"5h", `0:0  ""`, "1:2 fatal Parsing duration: the duration unit is not valid. Did you mean s?", 2},
		{"x", `0:0  ""`, "1:1 fatal Parsing literal: expecting 'integer'", 0},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := durationOption(r)
		if got, gotErr := g7ShowValue(v), describeError(err); got != c.want || gotErr != c.err || r.idx != c.idx {
			t.Errorf("durationOption(%q) = %s, %q, idx %d; want %s, %q, idx %d", c.in, got, gotErr, r.idx, c.want, c.err, c.idx)
		}
	}
}
