//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what multilineGraphQL — 변수가 있으면 속성은 버리고 무시 진단, 질의 템플릿, 줄 머리의 variables 객체, 머리·변수·닫는 "```"·{{ 오류와 위치
package hurl

import (
	"fmt"
	"strings"
	"testing"
)

func TestMultilineGraphQL(t *testing.T) {
	cases := []struct {
		in   string
		want string
		at   string
	}{
		{"graphql\nquery { a }\n```", "multiline graphql [] 2:1 \"query { a }\\n\" vars=none", "3:4"},
		{"graphql\n```", "multiline graphql [] 2:1 \"\" vars=none", "2:4"},
		{"graphql,escape\nq\\n\n```", "multiline graphql [escape] 2:1 \"q\\\\n\\n\" vars=none", "3:4"},
		{"graphql\nq\nvariables {\"x\": 1, \"y\": 2}\n```", "multiline graphql [] 2:1 \"q\\n\" vars=object 3:11 2", "4:4"},
		{"graphql\nq{{v}}\nvariables{}```", "multiline graphql [] 2:1 \"q{{v}}\\n\" vars=object 3:10 0", "3:15"},
		{"graphql\nvariables {}\n```", "multiline graphql [] 2:1 \"variables {}\\n\" vars=none", "3:4"},
		{"graphql\nq\nvariablesx\n```", "3:10 fatal Parsing GraphQL variables: GraphQL variables is not a valid JSON object", "3:10"},
		{"json\n{}\n```", "1:1 recoverable Parsing literal: expecting 'graphql'", "1:1"},
		{"graphql foo\n```", "1:9 fatal Parsing multiline: Invalid attribute foo", "1:12"},
		{"graphql\nq\nvariables [1]\n```", "3:11 fatal Parsing GraphQL variables: GraphQL variables is not a valid JSON object", "3:11"},
		{"graphql\nq\nvariables {}\nmore\n```", "4:1 fatal Parsing literal: expecting '```'", "4:2"},
		{"graphql\nq", "2:2 fatal Parsing literal: expecting '```'", "2:2"},
		{"graphql\n{{x\n```", "3:1 fatal Parsing literal: expecting '}}'", "3:4"},
		{"graphql\n{{x\nvariables {}\n```", "3:1 fatal Parsing literal: expecting '}}'", "4:4"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := multilineGraphQL(r)
		vars := "none"
		if v.Variables != nil {
			vars = fmt.Sprintf("%s %d:%d %d", v.Variables.Kind, v.Variables.Line, v.Variables.Col, len(v.Variables.Members))
		}
		got := describeError(err)
		if err == nil {
			got = fmt.Sprintf("%s %s [%s] %d:%d %q vars=%s", v.Kind, v.Lang, strings.Join(v.Attributes, " "), v.Template.Line, v.Template.Col, v.Template.String(), vars)
		}
		if at := fmt.Sprintf("%d:%d", r.here().Line, r.here().Col); got != c.want || at != c.at {
			t.Errorf("multilineGraphQL(%q) = %s, cursor %s; want %s, cursor %s", c.in, got, at, c.want, c.at)
		}
	}
	// with variables, hurl drops the attributes: reported as ignored input
	r := testReader("graphql,escape, novariable\nq\nvariables {}\n```")
	v, err := multilineGraphQL(r)
	ign := fmtJSON(*r.ignored)
	if err != nil || v.Attributes != nil || v.Variables == nil ||
		ign != `[{"File":"t.hurl","Line":1,"Col":1,"End":{"File":"","Line":0,"Col":0},"Phase":"parse","Level":"check","Code":"HUP-003","Message":"Hurl 6.0.0 drops the attributes escape, novariable of a GraphQL multiline string that has variables","Advice":"","Basis":null,"OperationID":""}]` {
		t.Errorf("attributes with variables: %v %v, ignored %s", describeError(err), v.Attributes, ign)
	}
}
