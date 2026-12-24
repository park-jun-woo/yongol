//ff:func feature=style type=test control=iteration dimension=1
//ff:what (*parser).applyRule — @apply의 위치·바이트 구간(; 포함)·유틸리티를 컴포넌트에 넣고 블록은 CSP-007, 빈 @apply는 CSP-009로 보고하는지 본다
package style

import (
	"fmt"
	"testing"
)

func TestParserApplyRule(t *testing.T) {
	cases := []struct{ src, model, next string }{
		{"@apply p-4 m-2; x", "apply@1:1 span=0-15 [p-4@1:8 m-2@1:12] []", " "},
		{"\n  @apply p-4 }", "apply@2:3 span=3-14 [p-4@2:10] []", "}"},
		{"@apply p-4", "apply@1:1 span=0-10 [p-4@1:8] []", ""},
		{"@apply ;", "apply@1:1 span=0-8 [] [CSP-009 1:1 @apply has no utility]", ""},
		{"@apply /* c */ }", "apply@1:1 span=0-15 [] [CSP-009 1:1 @apply has no utility]", "}"},
		{"@apply { p-4 } x", "apply@0:0 span=0-0 [] [CSP-007 1:1 @apply has a block]", " "},
	}
	for _, tc := range cases {
		p := paParser(tc.src)
		p.comp = &Component{Name: "btn"}
		p.skipSpace()
		p.applyRule()
		var utils, diags []string
		for _, u := range p.comp.Utilities {
			utils = append(utils, fmt.Sprintf("%s@%d:%d", u.Text, u.Pos.Line, u.Pos.Col))
		}
		for _, d := range p.diags {
			diags = append(diags, fmt.Sprintf("%s %d:%d %s", d.Code, d.Line, d.Col, d.Message))
		}
		got := fmt.Sprintf("apply@%d:%d span=%d-%d %v %v", p.comp.Apply.Line, p.comp.Apply.Col, p.comp.applyOff, p.comp.applyEnd, utils, diags)
		if got != tc.model || p.peek().text != tc.next {
			t.Errorf("%q: %s next %q; want %s next %q", tc.src, got, p.peek().text, tc.model, tc.next)
		}
	}
}
