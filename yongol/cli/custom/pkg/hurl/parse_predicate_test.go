//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what predicate — 선택적 "not "(공백이 없으면 되돌림, notEquals 포함), 술어 위치는 not 포함 시작, 실패는 not 뒤 위치
package hurl

import (
	"fmt"
	"testing"
)

func TestPredicate(t *testing.T) {
	cases := []struct {
		in   string
		want string
		idx  int
	}{
		{"== 1", "1:1 not=false == integer \"1\"", 4},
		{"not == 1", "1:1 not=true == integer \"1\"", 8},
		{"not\t exists", "1:1 not=true exists -", 11},
		{"notEquals 2", "1:1 not=false != integer \"2\"", 11},
		{"not not == 1", "1:5 fatal Parsing predicate: expecting a predicate", 4},
		{"not", "1:1 fatal Parsing predicate: expecting a predicate", 0},
		{"not   x", "1:7 fatal Parsing predicate: expecting a predicate", 6},
		{"> true", "1:3 fatal Parsing predicate value: invalid predicate value", 6},
	}
	for _, c := range cases {
		r := testReader(c.in)
		p, err := parsePredicate(r)
		val := "-"
		if p.Value != nil {
			val = fmt.Sprintf("%s %q", p.Value.Kind, p.Value.Text)
		}
		got := fmt.Sprintf("%d:%d not=%v %s %s", p.Line, p.Col, p.Not, p.Op, val)
		if err != nil {
			got = describeError(err)
		}
		if got != c.want || r.idx != c.idx {
			t.Errorf("predicate(%q) = %s (idx %d), want %s (idx %d)", c.in, got, r.idx, c.want, c.idx)
		}
	}
}
