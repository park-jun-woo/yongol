//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what hexValue — 16진 숫자들의 값(대소문자, 첫 비숫자에서 멈춤, 32비트에서 hurl처럼 넘쳐 돌아감), 첫 숫자가 없으면 회복 불가
package hurl

import "testing"

func TestHexValue(t *testing.T) {
	cases := []struct {
		in   string
		want int
		err  string
		idx  int
	}{
		{"1aF}", 0x1af, "", 3},
		{"0", 0, "", 1},
		{"7fffffff", 0x7fffffff, "", 8},
		{"ffffffffff", 0xffffffff, "", 10},
		{"100000041", 0x41, "", 9},
		{"g", 0, "1:1 fatal Parsing hexadecimal number: expecting a valid hexadecimal number", 1},
		{"", 0, "1:1 fatal Parsing hexadecimal number: expecting a valid hexadecimal number", 0},
	}
	for _, c := range cases {
		r := testReader(c.in)
		got, err := hexValue(r)
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("hexValue(%q) = %#x, %q, idx %d; want %#x, %q, idx %d", c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
