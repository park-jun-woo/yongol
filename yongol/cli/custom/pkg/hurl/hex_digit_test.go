//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what hexDigit — 16진 숫자 하나의 값, 아니거나 글 끝이면 시작 위치에서 회복 가능한 실패
package hurl

import "testing"

func TestHexDigit(t *testing.T) {
	cases := []struct {
		in   string
		want int
		err  string
		idx  int
	}{
		{"0", 0, "", 1},
		{"9x", 9, "", 1},
		{"a", 10, "", 1},
		{"F", 15, "", 1},
		{"g", 0, "1:1 recoverable Parsing hexadecimal number: expecting a valid hexadecimal number", 1},
		{"", 0, "1:1 recoverable Parsing hexadecimal number: expecting a valid hexadecimal number", 0},
	}
	for _, c := range cases {
		r := testReader(c.in)
		got, err := hexDigit(r)
		if e := describeError(err); got != c.want || e != c.err || r.idx != c.idx {
			t.Errorf("hexDigit(%q) = %d, %q (idx %d), want %d, %q (idx %d)", c.in, got, e, r.idx, c.want, c.err, c.idx)
		}
	}
}
