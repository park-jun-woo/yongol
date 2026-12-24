//ff:func feature=style type=test control=iteration dimension=1
//ff:what (*parser).variantRule — 공식 두 꼴의 @custom-variant dark만 Dark로 넣고 블록 꼴·dark 아님·비공식 선택자·두 번 선언을 CSP-008로, ; 없는 끝을 CSP-002로 보고하는지 본다
package style

import (
	"fmt"
	"strings"
	"testing"
)

func TestParserVariantRule(t *testing.T) {
	cases := []struct {
		src    string
		preset bool
		dark   string
		msg    string
		want   []string
	}{
		{"\n@custom-variant dark (&:where(.dark, .dark *));", false, "dark class &:where(.dark, .dark *) 2:1", "", nil},
		{"@custom-variant dark ( &:where( [data-theme='dark'] , [data-theme=\"dark\"] * ) );", false, "dark data-theme &:where( [data-theme='dark'] , [data-theme=\"dark\"] * ) 1:1", "", nil},
		{"@custom-variant dark { &:where(.dark *) { @slot; } }", false, "", "@custom-variant block form is not in the subset | write @custom-variant dark", []string{"CSP-008 1:1"}},
		{"@custom-variant midnight (&:where(.m *));", false, "", "only @custom-variant dark is in the subset", []string{"CSP-008 1:1"}},
		{"@custom-variant;", false, "", "only @custom-variant dark", []string{"CSP-008 1:1"}},
		{"@custom-variant \"dark\" (x);", false, "", "only @custom-variant dark", []string{"CSP-008 1:1"}},
		{"@custom-variant dark (&:is(.dark *));", false, "", `dark selector "(&:is(.dark *))" is not an official form`, []string{"CSP-008 1:1"}},
		{"@custom-variant dark;", false, "", "dark selector (none) is not an official form", []string{"CSP-008 1:1"}},
		{"@custom-variant dark (&:where(.dark, .dark *))", false, "", "@custom-variant is not closed by ;", []string{"CSP-002 1:1"}},
		{"@custom-variant dark (&:where(.dark, .dark *));", true, "dark media prior 0:0", "@custom-variant dark is declared twice", []string{"CSP-008 1:1"}},
	}
	for _, tc := range cases {
		p := paParser(tc.src)
		if tc.preset {
			p.sheet.Dark = &Variant{Name: "dark", Selector: "prior", Strategy: DarkMedia}
		}
		p.skipSpace()
		p.variantRule()
		expectDiags(t, p.diags, tc.want...)
		dark := ""
		if d := p.sheet.Dark; d != nil {
			dark = fmt.Sprintf("%s %s %s %d:%d", d.Name, d.Strategy, d.Selector, d.Pos.Line, d.Pos.Col)
		}
		if dark != tc.dark || !strings.Contains(paMessages(p.diags), tc.msg) || p.peek().text != "" {
			t.Errorf("%q: dark %q, messages %q, next %q", tc.src, dark, paMessages(p.diags), p.peek().text)
		}
	}
}
