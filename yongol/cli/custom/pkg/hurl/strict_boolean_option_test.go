//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what strictBooleanOption — 불리언 옵션 값(true/false, {{식}}), 실패는 회복 불가
package hurl

import "testing"

func TestStrictBooleanOption(t *testing.T) {
	cases := []struct {
		in, want, err string
		idx           int
	}{
		{"false", `1:1 bool "false"`, "", 5},
		{"{{ insecure }}", "1:1 placeholder {{insecure}}@1:4 fn=false", "", 14},
		{"1", `0:0  ""`, "1:1 fatal Parsing literal: expecting 'true|false'", 0},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := strictBooleanOption(r)
		if got, gotErr := g7ShowValue(v), describeError(err); got != c.want || gotErr != c.err || r.idx != c.idx {
			t.Errorf("strictBooleanOption(%q) = %s, %q, idx %d; want %s, %q, idx %d", c.in, got, gotErr, r.idx, c.want, c.err, c.idx)
		}
	}
}
