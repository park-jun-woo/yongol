//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what predicateFunc — 술어 순서(>= 앞 >, 옛 단어 꼴), 값 없는 술어, 허용 종류 검사(값 위치), 맞는 술어가 없으면 시작에서 "expecting a predicate"
package hurl

import (
	"fmt"
	"testing"
)

func TestPredicateFunc(t *testing.T) {
	cases := []struct {
		in   string
		want string
		idx  int
	}{
		{"== 1", "== integer \"1\" 1:4", 4},
		{"equals null", "== null \"null\" 1:8", 11},
		{"!=true", "!= bool \"true\" 1:3", 6},
		{">= 2.5", ">= float \"2.5\" 1:4", 6},
		{"greaterThan 3", "> integer \"3\" 1:13", 13},
		{"lessThanOrEquals 4", "<= integer \"4\" 1:18", 18},
		{"< 5", "< integer \"5\" 1:3", 3},
		{"startsWith hex,00;", "startsWith hex \"00\" 1:12", 18},
		{"matches /a/", "matches regex \"a\" 1:9", 11},
		{"includes null", "includes null \"null\" 1:10", 13},
		{"isIsoDate", "isIsoDate", 9},
		{"isNumber tail", "isNumber", 8},
		{"> true", "1:3 fatal Parsing predicate value: invalid predicate value", 6},
		{"contains 1", "1:10 fatal Parsing predicate value: invalid predicate value", 10},
		{"== x", "1:4 fatal Parsing predicate value: invalid predicate value", 3},
		{"equals1", "1:7 fatal Parsing space: expecting a space", 6},
		{"foo", "1:1 fatal Parsing predicate: expecting a predicate", 0},
	}
	for _, c := range cases {
		r := testReader(c.in)
		op, v, err := predicateFunc(r)
		got := op
		if v != nil {
			got = fmt.Sprintf("%s %s %q %d:%d", op, v.Kind, v.Text, v.Line, v.Col)
		}
		if err != nil {
			got = describeError(err)
		}
		if got != c.want || r.idx != c.idx {
			t.Errorf("predicateFunc(%q) = %s (idx %d), want %s (idx %d)", c.in, got, r.idx, c.want, c.idx)
		}
	}
}
