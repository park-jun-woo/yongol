//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what nullValue — null을 위치와 함께 null Value로, 아니면 회복 가능한 실패
package hurl

import (
	"fmt"
	"testing"
)

func TestNullValue(t *testing.T) {
	cases := []struct {
		in   string
		want string
		idx  int
	}{
		{"null tail", "1:1 null \"null\"", 4},
		{"nil", "1:1 recoverable Parsing literal: expecting 'null'", 0},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := nullValue(r)
		got := describeError(err)
		if err == nil {
			got = fmt.Sprintf("%d:%d %s %q", v.Line, v.Col, v.Kind, v.Text)
		}
		if got != c.want || r.idx != c.idx {
			t.Errorf("nullValue(%q) = %s (idx %d), want %s (idx %d)", c.in, got, r.idx, c.want, c.idx)
		}
	}
}
