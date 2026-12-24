//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what cookieAttribute — "[속성]"을 정규 철자 Value로(대소문자 무시, 안쪽 공백), "[" 없음은 회복 가능, 모르는 속성·"]" 없음은 회복 불가
package hurl

import "testing"

func TestCookieAttribute(t *testing.T) {
	cases := []struct {
		in, want, err string
		idx           int
	}{
		{"[Max-Age]", `1:2 string "Max-Age"/1`, "", 9},
		{"[ httponly ]", `1:3 string "HttpOnly"/1`, "", 12},
		{"[SAMESITE]x", `1:2 string "SameSite"/1`, "", 10},
		{"Path", `0:0  ""`, "1:1 recoverable Parsing literal: expecting '['", 0},
		{"[foo]", `0:0  ""`, "1:2 fatal Parsing cookie attribute: the cookie attribute is not valid", 4},
		{"[]", `0:0  ""`, "1:2 fatal Parsing cookie attribute: the cookie attribute is not valid", 1},
		{"[Path", `0:0  ""`, "1:6 fatal Parsing literal: expecting ']'", 5},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := cookieAttribute(r)
		if got, gotErr := g7ShowValue(v), describeError(err); got != c.want || gotErr != c.err || r.idx != c.idx {
			t.Errorf("cookieAttribute(%q) = %s, %q, idx %d; want %s, %q, idx %d", c.in, got, gotErr, r.idx, c.want, c.err, c.idx)
		}
	}
}
