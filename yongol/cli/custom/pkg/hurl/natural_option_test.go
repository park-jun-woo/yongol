//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what naturalOption — 0 이상 정수, {{식}} 대체, 음수·앞자리 0은 회복 불가 "expecting 'integer >= 0'"
package hurl

import "testing"

func TestNaturalOption(t *testing.T) {
	cases := []struct {
		in, want, err string
		idx           int
	}{
		{"0", `1:1 integer "0"`, "", 1},
		{"1024 # c", `1:1 integer "1024"`, "", 4},
		{"{{rate}}", "1:1 placeholder {{rate}}@1:3 fn=false", "", 8},
		{"-1", `0:0  ""`, "1:1 fatal Parsing literal: expecting 'integer >= 0'", 0},
		{"012", `0:0  ""`, "1:1 fatal Parsing literal: expecting 'integer >= 0'", 0},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := naturalOption(r)
		if got, gotErr := g7ShowValue(v), describeError(err); got != c.want || gotErr != c.err || r.idx != c.idx {
			t.Errorf("naturalOption(%q) = %s, %q, idx %d; want %s, %q, idx %d", c.in, got, gotErr, r.idx, c.want, c.err, c.idx)
		}
	}
}
