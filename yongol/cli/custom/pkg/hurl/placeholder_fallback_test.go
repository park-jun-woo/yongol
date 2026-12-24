//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what placeholderFallback — 처음 자리로 돌아가 {{식}}을 읽음, 실패는 그 자리의 회복 불가 "expecting 'want'"
package hurl

import "testing"

func TestPlaceholderFallback(t *testing.T) {
	cases := []struct {
		in           string
		moved, start int
		expect       string
		want, err    string
		idx          int
	}{
		{"{{x}}", 3, 0, "integer", "1:1 placeholder {{x}}@1:3 fn=false", "", 5},
		{"a {{ newUuid }} b", 5, 2, "integer", "1:3 placeholder {{newUuid}}@1:6 fn=true", "", 15},
		{"tru", 3, 0, "true|false", `0:0  ""`, "1:1 fatal Parsing literal: expecting 'true|false'", 0},
		{"{{ }}", 2, 0, "integer >= 0", `0:0  ""`, "1:4 fatal Parsing literal: expecting 'integer >= 0'", 3},
	}
	for _, c := range cases {
		r := testReader(c.in)
		r.idx = c.moved
		v, err := placeholderFallback(r, c.start, c.expect)
		if got, gotErr := g7ShowValue(v), describeError(err); got != c.want || gotErr != c.err || r.idx != c.idx {
			t.Errorf("placeholderFallback(%q, %d, %q) = %s, %q, idx %d; want %s, %q, idx %d", c.in, c.start, c.expect, got, gotErr, r.idx, c.want, c.err, c.idx)
		}
	}
}
