//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what unicodeEscape — "{16진}"을 코드 포인트로. "{"·"}" 없음, 16진 숫자 없음, 서로게이트·범위 밖은 회복 불가(위치 포함)
package hurl

import "testing"

func TestUnicodeEscape(t *testing.T) {
	cases := []struct {
		in   string
		want rune
		err  string
		idx  int
	}{
		{"{41}", 'A', "", 4},
		{"{1F600}x", 0x1F600, "", 7},
		{"{10FFFF}", 0x10FFFF, "", 8},
		{"{100000041}", 'A', "", 11}, // hurl 6.0.0 wraps at 32 bits
		{"41}", 0, "1:1 fatal Parsing literal: expecting '{'", 1},
		{"{}", 0, "1:2 fatal Parsing hexadecimal number: expecting a valid hexadecimal number", 2},
		{"{d800}", 0, "1:6 fatal Parsing unicode literal: Invalid unicode literal", 5},
		{"{110000}", 0, "1:8 fatal Parsing unicode literal: Invalid unicode literal", 7},
		{"{41", 0, "1:4 fatal Parsing literal: expecting '}'", 3},
		{"{41x", 0, "1:4 fatal Parsing literal: expecting '}'", 4},
	}
	for _, c := range cases {
		r := testReader(c.in)
		got, err := unicodeEscape(r)
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("unicodeEscape(%q) = %q, %q, idx %d; want %q, %q, idx %d", c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
