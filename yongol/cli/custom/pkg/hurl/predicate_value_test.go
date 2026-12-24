//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what predicateValue — 술어 값 11가지 꼴, 아무 꼴도 아니면 "invalid predicate value", 꼴 안의 실패는 그 오류 그대로(모두 회복 불가)
package hurl

import (
	"fmt"
	"testing"
)

func TestPredicateValue(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"null", "1:1 null \"null\""},
		{"false", "1:1 bool \"false\""},
		{"-1.50", "1:1 float \"-1.50\""},
		{"42", "1:1 integer \"42\""},
		{"file, a.txt ;", "1:1 file \"a.txt\""},
		{"hex,0aFf;", "1:1 hex \"0aFf\""},
		{"base64,YQ==;", "1:1 base64 \"YQ==\""},
		{"{{ count }}", "1:1 placeholder \"count\""},
		{`"a{{x}}"`, "1:1 string \"a{{x}}\""},
		{"```\nabc\n```", "1:1 multiline \"abc\\n\""},
		{"`b`", "1:1 string \"b\""},
		{"/r+/", "1:1 regex \"r+\""},
		{"x", "1:1 fatal Parsing predicate value: invalid predicate value"},
		{"", "1:1 fatal Parsing predicate value: invalid predicate value"},
		{"hex,abc;", "1:8 fatal Parsing hex bytearray: expecting an even number of hex digits"},
		{"012", "1:4 fatal Parsing literal: expecting 'natural'"},
		{`"abc`, "1:5 fatal Parsing literal: expecting '\"'"},
	}
	for _, c := range cases {
		v, err := predicateValue(testReader(c.in))
		text := v.Text
		if v.Template != nil {
			text = v.Template.String()
		}
		if v.Placeholder != nil {
			text = v.Placeholder.Name
		}
		got := fmt.Sprintf("%d:%d %s %q", v.Line, v.Col, v.Kind, text)
		if err != nil {
			got = describeError(err)
		}
		if got != c.want {
			t.Errorf("predicateValue(%q) = %s, want %s", c.in, got, c.want)
		}
	}
}
