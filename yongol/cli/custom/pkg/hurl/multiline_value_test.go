//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what multilineValue — "```" 뒤 json·xml·graphql·일반 갈래 고르기, 위치는 "```" 자리(없으면 0:0), "```" 없음은 회복 가능, 갈래 오류는 회복 불가
package hurl

import (
	"fmt"
	"strings"
	"testing"
)

func TestMultilineValue(t *testing.T) {
	cases := []struct {
		in   string
		want string
		at   string
	}{
		{"```\nx\n```", "1:1 multiline  [] \"x\\n\" false", "3:4"},
		{"```json\n{}\n```", "1:1 multiline json [] \"{}\\n\" false", "3:4"},
		{"```xml,escape\n<a/>\n```", "1:1 multiline xml [escape] \"<a/>\\n\" false", "3:4"},
		{"```graphql\n{ a }\nvariables {}\n```", "1:1 multiline graphql [] \"{ a }\\n\" true", "4:4"},
		{"``` novariable\nx```", "1:1 multiline  [novariable] \"x\" false", "2:5"},
		{"``x\n", "1:1 recoverable Parsing literal: expecting '```' 0:0", "1:1"},
		{"", "1:1 recoverable Parsing literal: expecting '```' 0:0", "1:1"},
		{"```foo\n", "1:4 fatal Parsing multiline: Invalid attribute foo 1:1", "1:7"},
		{"```jsonx\n", "1:8 fatal Parsing multiline: Invalid attribute x 1:1", "1:9"},
		{"```json\nabc", "2:4 fatal Parsing literal: expecting '```' 1:1", "2:4"},
		{"```graphql\nq\nvariables 1\n```", "3:11 fatal Parsing GraphQL variables: GraphQL variables is not a valid JSON object 1:1", "3:11"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := multilineValue(r)
		got := fmt.Sprintf("%s %d:%d", describeError(err), v.Line, v.Col)
		if err == nil {
			got = fmt.Sprintf("%d:%d %s %s [%s] %q %v", v.Line, v.Col, v.Kind, v.Lang, strings.Join(v.Attributes, " "), v.Template.String(), v.Variables != nil)
		}
		if at := fmt.Sprintf("%d:%d", r.here().Line, r.here().Col); got != c.want || at != c.at {
			t.Errorf("multilineValue(%q) = %s, cursor %s; want %s, cursor %s", c.in, got, at, c.want, c.at)
		}
	}
}
