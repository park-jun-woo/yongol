//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what naturalValue — 0 이상 정수를 글 그대로 정수 Value로, 숫자 없음은 회복 가능, 앞자리 0은 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestNaturalValue(t *testing.T) {
	cases := []struct {
		in   string
		want string
		idx  int
	}{
		{"42 tail", "1:1 integer \"42\"", 2},
		{"0", "1:1 integer \"0\"", 1},
		{"18446744073709551615", "1:1 integer \"18446744073709551615\"", 20},
		{"x", "1:1 recoverable Parsing literal: expecting 'natural'", 1},
		{"-1", "1:1 recoverable Parsing literal: expecting 'natural'", 1},
		{"012", "1:2 fatal Parsing literal: expecting 'natural'", 3},
		{"18446744073709551616", "1:2 fatal Parsing literal: expecting 'natural'", 20},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := naturalValue(r)
		got := describeError(err)
		if err == nil {
			got = fmt.Sprintf("%d:%d %s %q", v.Line, v.Col, v.Kind, v.Text)
		}
		if got != c.want || r.idx != c.idx {
			t.Errorf("naturalValue(%q) = %s (idx %d), want %s (idx %d)", c.in, got, r.idx, c.want, c.idx)
		}
	}
}
