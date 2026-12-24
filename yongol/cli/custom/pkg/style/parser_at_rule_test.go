//ff:func feature=style type=test control=iteration dimension=1
//ff:what (*parser).atRule — 이름(대소문자 무시)으로 @import·@theme·@layer·@custom-variant를 나누고 나머지는 CSP-003으로 건너뛰는지 본다
package style

import (
	"fmt"
	"strings"
	"testing"
)

func TestParserAtRule(t *testing.T) {
	cases := []struct {
		src, msg, model string
		want            []string
	}{
		{`@import "a"; x`, "", "1 0 0 false", nil},
		{`@IMPORT "a";`, "", "1 0 0 false", nil},
		{"@theme { --color-a: red; }", "", "0 1 0 false", nil},
		{"@Layer components { .a { @apply p-4; } }", "", "0 0 1 false", nil},
		{"@custom-variant dark (&:where(.dark, .dark *));", "", "0 0 0 true", nil},
		{"@media print { .a { color: red; } } x", "@media is not in the subset | use variants in @apply", "0 0 0 false", []string{"CSP-003 1:1"}},
		{"@TAILWIND base; x", "@tailwind is not in the subset | Tailwind v4 reads", "0 0 0 false", []string{"CSP-003 1:1"}},
	}
	for _, tc := range cases {
		p := paParser(tc.src)
		p.atRule()
		expectDiags(t, p.diags, tc.want...)
		model := fmt.Sprint(len(p.sheet.Imports), len(p.sheet.Tokens), len(p.sheet.Components), p.sheet.Dark != nil)
		if model != tc.model || !strings.Contains(paMessages(p.diags), tc.msg) || strings.TrimSpace(p.peek().text) != "" {
			t.Errorf("%q: model %q, messages %q, next %q", tc.src, model, paMessages(p.diags), p.peek().text)
		}
	}
}
