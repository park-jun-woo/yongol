//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what graphQLHead — "graphql", 공백, 선택적 ",", 속성, 줄바꿈; 이름이 다르면 회복 가능, 속성·줄바꿈 오류는 회복 불가
package hurl

import (
	"fmt"
	"strings"
	"testing"
)

func TestGraphQLHead(t *testing.T) {
	cases := []struct {
		in   string
		want string
		at   string
	}{
		{"graphql\nq", "multiline graphql [] <nil>", "2:1"},
		{"graphql  ,escape\r\nq", "multiline graphql [escape] <nil>", "2:1"},
		{"graphql escape, novariable\n", "multiline graphql [escape novariable] <nil>", "2:1"},
		{"graphql,\n", "multiline graphql [] <nil>", "2:1"},
		{"json\n", "1:1 recoverable Parsing literal: expecting 'graphql'", "1:1"},
		{"graph\n", "1:1 recoverable Parsing literal: expecting 'graphql'", "1:1"},
		{"graphql bad\n", "1:9 fatal Parsing multiline: Invalid attribute bad", "1:12"},
		{"graphqlx\n", "1:8 fatal Parsing multiline: Invalid attribute x", "1:9"},
		{"graphql", "1:8 fatal Parsing literal: expecting 'newline'", "1:8"},
		{"graphql\r", "1:8 fatal Parsing literal: expecting 'newline'", "1:9"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := graphQLHead(r)
		got := describeError(err)
		if err == nil {
			got = fmt.Sprintf("%s %s [%s] %v", v.Kind, v.Lang, strings.Join(v.Attributes, " "), v.Template)
		}
		if at := fmt.Sprintf("%d:%d", r.here().Line, r.here().Col); got != c.want || at != c.at {
			t.Errorf("graphQLHead(%q) = %s, cursor %s; want %s, cursor %s", c.in, got, at, c.want, c.at)
		}
	}
}
