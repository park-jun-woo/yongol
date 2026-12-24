//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what countOption — -1 이상 정수, {{식}} 대체, -2 이하·숫자 아님은 회복 불가 "expecting 'integer >= -1'"
package hurl

import "testing"

func TestCountOption(t *testing.T) {
	cases := []struct {
		in, want, err string
		idx           int
	}{
		{"-1", `1:1 integer "-1"`, "", 2},
		{"5 # c", `1:1 integer "5"`, "", 1},
		{"{{n}}", "1:1 placeholder {{n}}@1:3 fn=false", "", 5},
		{"-2", `0:0  ""`, "1:1 fatal Parsing literal: expecting 'integer >= -1'", 0},
		{"x", `0:0  ""`, "1:1 fatal Parsing literal: expecting 'integer >= -1'", 0},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := countOption(r)
		if got, gotErr := g7ShowValue(v), describeError(err); got != c.want || gotErr != c.err || r.idx != c.idx {
			t.Errorf("countOption(%q) = %s, %q, idx %d; want %s, %q, idx %d", c.in, got, gotErr, r.idx, c.want, c.err, c.idx)
		}
	}
}
