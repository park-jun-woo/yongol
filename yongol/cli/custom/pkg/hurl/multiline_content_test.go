//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what multilineContent — "```" 앞까지 템플릿(조각·자리표시자·이스케이프), 닫는 "```" 없음·닫히지 않은 {{는 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestMultilineContent(t *testing.T) {
	cases := []struct {
		in     string
		escape bool
		want   string
		at     string
	}{
		{"hello\n```", false, "1:1 1 \"hello\\n\"", "2:4"},
		{"```rest", false, "1:1 0 \"\"", "1:4"},
		{"a{{x}}b\n```\n", false, "1:1 3 \"a{{x}}b\\n\"", "2:4"},
		{"a\\tb\n```", false, "1:1 1 \"a\\\\tb\\n\"", "2:4"},
		{"a\\tb\n```", true, "1:1 1 \"a\\tb\\n\"", "2:4"},
		{"a`` b\n```", false, "1:1 1 \"a`` b\\n\"", "2:4"},
		{"x\\qy```", true, "1:1 1 \"xy\"", "1:8"},
		{"abc", false, "1:4 fatal Parsing literal: expecting '```'", "1:4"},
		{"ab\n``", false, "2:3 fatal Parsing literal: expecting '```'", "2:3"},
		{"a\\", true, "1:3 fatal Parsing literal: expecting '```'", "1:3"},
		{"a\\q```", true, "1:7 fatal Parsing literal: expecting '```'", "1:7"},
		{"{{x\n```", false, "2:1 fatal Parsing literal: expecting '}}'", "2:4"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		tpl, err := multilineContent(r, c.escape)
		got := fmt.Sprintf("%d:%d %d %q", tpl.Line, tpl.Col, len(tpl.Parts), tpl.String())
		if err != nil {
			got = describeError(err)
		}
		if at := fmt.Sprintf("%d:%d", r.here().Line, r.here().Col); got != c.want || at != c.at {
			t.Errorf("multilineContent(%q, %v) = %s, cursor %s; want %s, cursor %s", c.in, c.escape, got, at, c.want, c.at)
		}
	}
}
