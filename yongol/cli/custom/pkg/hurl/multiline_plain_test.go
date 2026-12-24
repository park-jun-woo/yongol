//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what multilinePlain — 언어 없는 여러 줄 글(공백, 선택적 ",", 속성, 줄바꿈, 내용)과 단계별 회복 불가 오류
package hurl

import (
	"fmt"
	"strings"
	"testing"
)

func TestMultilinePlain(t *testing.T) {
	cases := []struct {
		in   string
		want string
		at   string
	}{
		{"\nhello\n```", "multiline  [] 2:1 1 \"hello\\n\"", "3:4"},
		{" ,escape\n\\t\n```", "multiline  [escape] 2:1 1 \"\\t\\n\"", "3:4"},
		{"\t novariable\r\n{{a}}```", "multiline  [novariable] 2:1 1 \"{{a}}\"", "2:9"},
		{"\n\\t\n```", "multiline  [] 2:1 1 \"\\\\t\\n\"", "3:4"},
		{"\n```", "multiline  [] 2:1 0 \"\"", "2:4"},
		{"foo\n", "1:1 fatal Parsing multiline: Invalid attribute foo", "1:4"},
		{"", "1:1 fatal Parsing literal: expecting 'newline'", "1:1"},
		{"\r", "1:1 fatal Parsing literal: expecting 'newline'", "1:2"},
		{"\nabc", "2:4 fatal Parsing literal: expecting '```'", "2:4"},
		{"\n{{a\n```", "3:1 fatal Parsing literal: expecting '}}'", "3:4"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := multilinePlain(r)
		got := describeError(err)
		if err == nil {
			got = fmt.Sprintf("%s %s [%s] %d:%d %d %q", v.Kind, v.Lang, strings.Join(v.Attributes, " "), v.Template.Line, v.Template.Col, len(v.Template.Parts), v.Template.String())
		}
		if at := fmt.Sprintf("%d:%d", r.here().Line, r.here().Col); got != c.want || at != c.at {
			t.Errorf("multilinePlain(%q) = %s, cursor %s; want %s, cursor %s", c.in, got, at, c.want, c.at)
		}
	}
}
