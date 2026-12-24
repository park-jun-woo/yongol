//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what hexBytesValue — "hex,숫자;"(Text는 숫자, 앞뒤 공백 허용), hex 없음은 회복 가능, "," 없음·홀수 자리·";" 없음은 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestHexBytesValue(t *testing.T) {
	cases := []struct {
		in   string
		want string
		idx  int
	}{
		{"hex,0aFf; tail", "1:1 hex \"0aFf\"", 9},
		{"hex, \t09af ;", "1:1 hex \"09af\"", 12},
		{"hex,;", "1:1 hex \"\"", 5},
		{"x", "1:1 recoverable Parsing literal: expecting 'hex'", 0},
		{"hex;", "1:4 fatal Parsing literal: expecting ','", 4},
		{"hex,abc;", "1:8 fatal Parsing hex bytearray: expecting an even number of hex digits", 7},
		{"hex,ab", "1:7 fatal Parsing literal: expecting ';'", 6},
		{"hex,abg;", "1:7 fatal Parsing literal: expecting ';'", 7},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := hexBytesValue(r)
		got := describeError(err)
		if err == nil {
			got = fmt.Sprintf("%d:%d %s %q", v.Line, v.Col, v.Kind, v.Text)
		}
		if got != c.want || r.idx != c.idx {
			t.Errorf("hexBytesValue(%q) = %s (idx %d), want %s (idx %d)", c.in, got, r.idx, c.want, c.idx)
		}
	}
}
