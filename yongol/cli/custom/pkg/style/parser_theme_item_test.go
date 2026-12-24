//ff:func feature=style type=test control=iteration dimension=1
//ff:what (*parser).themeItem — --name 선언은 토큰으로, 빈 ; 는 건너뛰고, at-rule·일반 속성·규칙은 CSP-005로 보고하고 건너뛰는지 본다
package style

import (
	"strings"
	"testing"
)

func TestParserThemeItem(t *testing.T) {
	cases := []struct {
		src, msg, next string
		tokens         int
		want           []string
	}{
		{"--color-a: red; x", "", " ", 1, nil},
		{"; x", "", " ", 0, nil},
		{"@keyframes spin { to { rotate: 1turn; } } x", "@keyframes in @theme is not in the subset", " ", 0, []string{"CSP-005 1:1"}},
		{"@import \"a\"; x", "@import in @theme", " ", 0, []string{"CSP-005 1:1"}},
		{"color: red; x", "only --name: value; declarations are theme tokens", " ", 0, []string{"CSP-005 1:1"}},
		{".a { color: red; } x", "a plain CSS property or rule in @theme is not read", " ", 0, []string{"CSP-005 1:1"}},
		{"color: red }", "only --name", "}", 0, []string{"CSP-005 1:1"}},
	}
	for _, tc := range cases {
		p := paParser(tc.src)
		p.themeItem()
		expectDiags(t, p.diags, tc.want...)
		if len(p.sheet.Tokens) != tc.tokens || !strings.Contains(paMessages(p.diags), tc.msg) || p.peek().text != tc.next {
			t.Errorf("%q: tokens %q, messages %q, next %q", tc.src, paTokens(p.sheet), paMessages(p.diags), p.peek().text)
		}
	}
}
