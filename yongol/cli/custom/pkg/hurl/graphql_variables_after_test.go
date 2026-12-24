//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what graphQLVariablesAfter — 줄바꿈 뒤에만 variables 블록을 읽고, 없으면 커서를 되돌리며, 틀린 블록은 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestGraphQLVariablesAfter(t *testing.T) {
	cases := []struct {
		in   string
		c    rune
		want string
		at   string
	}{
		{"variables {}\n```", 'a', "none", "1:1"},
		{"variables {}\n```", '\r', "none", "1:1"},
		{"query\n```", '\n', "none", "1:1"},
		{"variablez {}", '\n', "none", "1:1"},
		{"variables {}\n```", '\n', "object 1:11 0", "2:1"},
		{"variables {\"x\": 1}```", '\n', "object 1:11 1", "1:19"},
		{"variables [", '\n', "1:11 fatal Parsing GraphQL variables: GraphQL variables is not a valid JSON object", "1:11"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := graphQLVariablesAfter(r, c.c)
		got := describeError(err)
		if v != nil {
			got = fmt.Sprintf("%s %d:%d %d", v.Kind, v.Line, v.Col, len(v.Members))
		}
		if err == nil && v == nil {
			got = "none"
		}
		if at := fmt.Sprintf("%d:%d", r.here().Line, r.here().Col); got != c.want || at != c.at {
			t.Errorf("graphQLVariablesAfter(%q, %q) = %s, cursor %s; want %s, cursor %s", c.in, c.c, got, at, c.want, c.at)
		}
	}
}
