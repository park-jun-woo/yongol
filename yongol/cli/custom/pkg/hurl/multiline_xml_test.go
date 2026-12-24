//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what multilineXML — ```xml 여러 줄 글(언어 xml, 속성, 내용)과 xml이 아닐 때 회복 가능한 실패, 닫는 "```" 없음
package hurl

import (
	"fmt"
	"strings"
	"testing"
)

func TestMultilineXML(t *testing.T) {
	cases := []struct {
		in   string
		want string
		at   string
	}{
		{"xml\n<a>{{v}}</a>\n```", "multiline xml [] 2:1 3 \"<a>{{v}}</a>\\n\"", "3:4"},
		{"xml, novariable\n<a/>```", "multiline xml [novariable] 2:1 1 \"<a/>\"", "2:8"},
		{"json\n{}\n```", "1:1 recoverable Parsing literal: expecting 'xml'", "1:1"},
		{"xml\n<a/>", "2:5 fatal Parsing literal: expecting '```'", "2:5"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := multilineXML(r)
		got := describeError(err)
		if err == nil {
			got = fmt.Sprintf("%s %s [%s] %d:%d %d %q", v.Kind, v.Lang, strings.Join(v.Attributes, " "), v.Template.Line, v.Template.Col, len(v.Template.Parts), v.Template.String())
		}
		if at := fmt.Sprintf("%d:%d", r.here().Line, r.here().Col); got != c.want || at != c.at {
			t.Errorf("multilineXML(%q) = %s, cursor %s; want %s, cursor %s", c.in, got, at, c.want, c.at)
		}
	}
}
