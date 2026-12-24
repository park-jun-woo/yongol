//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what booleanOption — true/false 값, {{식}} 대체, 둘 다 아니면 회복 불가 "expecting 'true|false'"
package hurl

import "testing"

func TestBooleanOption(t *testing.T) {
	cases := []struct {
		in, want, err string
		idx           int
	}{
		{"true", `1:1 bool "true"`, "", 4},
		{"false # c", `1:1 bool "false"`, "", 5},
		{"{{flag}}", "1:1 placeholder {{flag}}@1:3 fn=false", "", 8},
		{"yes", `0:0  ""`, "1:1 fatal Parsing literal: expecting 'true|false'", 0},
		{"{{}}", `0:0  ""`, "1:3 fatal Parsing literal: expecting 'true|false'", 2},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := booleanOption(r)
		if got, gotErr := g7ShowValue(v), describeError(err); got != c.want || gotErr != c.err || r.idx != c.idx {
			t.Errorf("booleanOption(%q) = %s, %q, idx %d; want %s, %q, idx %d", c.in, got, gotErr, r.idx, c.want, c.err, c.idx)
		}
	}
}
