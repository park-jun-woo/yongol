//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what boolValue — true/false를 글 그대로 bool Value로, 아니면 회복 가능한 실패
package hurl

import (
	"fmt"
	"testing"
)

func TestBoolValue(t *testing.T) {
	cases := []struct {
		in   string
		want string
		idx  int
	}{
		{"true tail", "1:1 bool \"true\"", 4},
		{"false", "1:1 bool \"false\"", 5},
		{"nope", "1:1 recoverable Parsing literal: expecting 'true|false'", 1},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := boolValue(r)
		got := describeError(err)
		if err == nil {
			got = fmt.Sprintf("%d:%d %s %q", v.Line, v.Col, v.Kind, v.Text)
		}
		if got != c.want || r.idx != c.idx {
			t.Errorf("boolValue(%q) = %s (idx %d), want %s (idx %d)", c.in, got, r.idx, c.want, c.idx)
		}
	}
}
