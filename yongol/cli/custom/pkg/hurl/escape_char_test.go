//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what escapeChar — 모든 이스케이프의 값, \u{..}, "\" 없음은 회복 가능, 모르는 글자·끝·잘못된 \u는 회복 불가(위치 포함)
package hurl

import "testing"

func TestEscapeChar(t *testing.T) {
	cases := []struct {
		in   string
		want rune
		err  string
		idx  int
	}{
		{"\\#", '#', "", 2},
		{"\\\"", '"', "", 2},
		{"\\`", '`', "", 2},
		{"\\\\", '\\', "", 2},
		{"\\/", '/', "", 2},
		{"\\b", '\b', "", 2},
		{"\\n", '\n', "", 2},
		{"\\f", '\f', "", 2},
		{"\\r", '\r', "", 2},
		{"\\tx", '\t', "", 2},
		{"\\u{e9}x", 'é', "", 6},
		{"\\u{zz}", 0, "1:4 fatal Parsing hexadecimal number: expecting a valid hexadecimal number", 4},
		{"x\\n", 0, "1:1 recoverable Parsing literal: expecting '\\'", 0},
		{"\\q", 0, "1:2 fatal Parsing escape character: the escaping sequence is not valid", 2},
		{"\\:", 0, "1:2 fatal Parsing escape character: the escaping sequence is not valid", 2},
		{"\\", 0, "1:2 fatal Parsing escape character: the escaping sequence is not valid", 1},
	}
	for _, c := range cases {
		r := testReader(c.in)
		got, err := escapeChar(r)
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("escapeChar(%q) = %q, %q, idx %d; want %q, %q, idx %d", c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
