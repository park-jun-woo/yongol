//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what variableValue — variable 옵션 값(null, bool, 정수, 실수, "글", 줄 끝까지 글), 실패는 그 자리의 "expecting 'variable value'"
package hurl

import "testing"

func TestVariableValue(t *testing.T) {
	cases := []struct {
		in, want, err string
		idx           int
	}{
		{"null", `1:1 null "null"`, "", 4},
		{"true", `1:1 bool "true"`, "", 4},
		{"-12", `1:1 integer "-12"`, "", 3},
		{"1.50", `1:1 float "1.50"`, "", 4},
		{`"a b" # c`, `1:1 string "a b"/1`, "", 5},
		{"hello {{name}} # c", `1:1 string "hello {{name}}"/2`, "", 14},
		{"01", `0:0  ""`, "1:3 fatal Parsing literal: expecting 'variable value'", 2},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := variableValue(r)
		if got, gotErr := g7ShowValue(v), describeError(err); got != c.want || gotErr != c.err || r.idx != c.idx {
			t.Errorf("variableValue(%q) = %s, %q, idx %d; want %s, %q, idx %d", c.in, got, gotErr, r.idx, c.want, c.err, c.idx)
		}
	}
}
