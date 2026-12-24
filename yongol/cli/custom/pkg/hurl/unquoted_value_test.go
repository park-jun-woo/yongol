//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what unquotedValue — 줄 끝까지 글을 문자열 Value로(뒤 공백·주석 제외, 자리표시자, 빈 글, 잘못된 이스케이프)
package hurl

import "testing"

func TestUnquotedValue(t *testing.T) {
	cases := []struct {
		in, want, err string
		idx           int
	}{
		{"hello world  # c", `1:1 string "hello world"/1`, "", 11},
		{"a{{x}}b\nnext", `1:1 string "a{{x}}b"/3`, "", 7},
		{"", `1:1 string ""/0`, "", 0},
		{"a\\q", `0:0  ""`, "1:3 fatal Parsing escape character: the escaping sequence is not valid", 3},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := unquotedValue(r)
		if got, gotErr := g7ShowValue(v), describeError(err); got != c.want || gotErr != c.err || r.idx != c.idx {
			t.Errorf("unquotedValue(%q) = %s, %q, idx %d; want %s, %q, idx %d", c.in, got, gotErr, r.idx, c.want, c.err, c.idx)
		}
	}
}
