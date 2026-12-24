//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what multilineText — 위치 없이(Pos는 호출자 몫) 언어 이름, 선택적 ",", 속성(escape면 이스케이프 해석), 줄바꿈, 내용; 단계별 오류 위치와 회복 여부
package hurl

import (
	"fmt"
	"strings"
	"testing"
)

func TestMultilineText(t *testing.T) {
	cases := []struct {
		in   string
		lang string
		want string
		at   string
	}{
		{"json\n{\"a\": 1}\n```", "json", "0:0 multiline json [] 2:1 1 \"{\\\"a\\\": 1}\\n\"", "3:4"},
		{"xml\n<a/>\n```x", "xml", "0:0 multiline xml [] 2:1 1 \"<a/>\\n\"", "3:4"},
		{"json,escape\n\\u{41}\n```", "json", "0:0 multiline json [escape] 2:1 1 \"A\\n\"", "3:4"},
		{"json escape \r\n\\t```", "json", "0:0 multiline json [escape] 2:1 1 \"\\t\"", "2:6"},
		{"json\n\\t```", "json", "0:0 multiline json [] 2:1 1 \"\\\\t\"", "2:6"},
		{"json,novariable\n{{x}}\n```", "json", "0:0 multiline json [novariable] 2:1 2 \"{{x}}\\n\"", "3:4"},
		{"xml\n", "json", "1:1 recoverable Parsing literal: expecting 'json'", "1:1"},
		{"json foo\n", "json", "1:6 fatal Parsing multiline: Invalid attribute foo", "1:9"},
		{"json5\n", "json", "1:5 fatal Parsing multiline: Invalid attribute 5", "1:6"},
		{"json", "json", "1:5 fatal Parsing literal: expecting 'newline'", "1:5"},
		{"json\r", "json", "1:5 fatal Parsing literal: expecting 'newline'", "1:6"},
		{"json\nabc", "json", "2:4 fatal Parsing literal: expecting '```'", "2:4"},
		{"json\n{{x\n```", "json", "3:1 fatal Parsing literal: expecting '}}'", "3:4"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := multilineText(r, c.lang)
		got := describeError(err)
		if err == nil {
			got = fmt.Sprintf("%d:%d %s %s [%s] %d:%d %d %q", v.Line, v.Col, v.Kind, v.Lang, strings.Join(v.Attributes, " "), v.Template.Line, v.Template.Col, len(v.Template.Parts), v.Template.String())
		}
		if at := fmt.Sprintf("%d:%d", r.here().Line, r.here().Col); got != c.want || at != c.at {
			t.Errorf("multilineText(%q, %q) = %s, cursor %s; want %s, cursor %s", c.in, c.lang, got, at, c.want, c.at)
		}
	}
}
