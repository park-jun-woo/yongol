//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what graphQLVariables — "variables" 뒤 JSON 객체와 뒤 공백·줄바꿈; 이름이 다르면 회복 가능, 객체가 아니면 객체 자리에서 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestGraphQLVariables(t *testing.T) {
	cases := []struct {
		in   string
		want string
		at   string
	}{
		{"variables {\"a\": 1}  \n\r\n\tX", "object 1:11 1 a", "3:2"},
		{"variables{\"k\": \"v\", \"n\": null}", "object 1:10 2 k", "1:31"},
		{"variables \t{}\n```", "object 1:12 0 -", "2:1"},
		{"variable {}", "1:1 recoverable Parsing literal: expecting 'variables'", "1:1"},
		{"variables [1]", "1:11 fatal Parsing GraphQL variables: GraphQL variables is not a valid JSON object", "1:11"},
		{"variables {\"a\": }", "1:11 fatal Parsing GraphQL variables: GraphQL variables is not a valid JSON object", "1:17"},
		{"variables {\"a\": 1,}", "1:11 fatal Parsing GraphQL variables: GraphQL variables is not a valid JSON object", "1:19"},
		{"variables", "1:10 fatal Parsing GraphQL variables: GraphQL variables is not a valid JSON object", "1:10"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := graphQLVariables(r)
		key := "-"
		if len(v.Members) > 0 {
			key = v.Members[0].Key.String()
		}
		got := fmt.Sprintf("%s %d:%d %d %s", v.Kind, v.Line, v.Col, len(v.Members), key)
		if err != nil {
			got = describeError(err)
		}
		if at := fmt.Sprintf("%d:%d", r.here().Line, r.here().Col); got != c.want || at != c.at {
			t.Errorf("graphQLVariables(%q) = %s, cursor %s; want %s, cursor %s", c.in, got, at, c.want, c.at)
		}
	}
}
