//ff:func feature=style type=test control=iteration dimension=1
//ff:what (*parser).themeRule — @theme 블록의 토큰을 읽고 옵션은 첫 옵션 위치에, 블록 없음은 @theme 위치에 CSP-005로 보고하는지 본다
package style

import (
	"strings"
	"testing"
)

func TestParserThemeRule(t *testing.T) {
	cases := []struct {
		src, msg, next string
		tokens         int
		want           []string
	}{
		{"@theme { --color-a: red; --color-b: blue } x", "", " ", 2, nil},
		{"@theme /* c */ {} x", "", " ", 0, nil},
		{"@theme inline static {\n  --color-a: red;\n}", "@theme option inline is not in the subset", "", 1, []string{"CSP-005 1:8"}},
		{"@theme; x", "@theme has no block", " ", 0, []string{"CSP-005 1:1"}},
		{"@theme", "@theme has no block", "", 0, []string{"CSP-005 1:1"}},
		{"@theme } x", "@theme has no block", "}", 0, []string{"CSP-005 1:1"}},
		{"@theme {\n  --color-a: red;", "block is not closed by }", "", 1, []string{"CSP-002 1:8"}},
	}
	for _, tc := range cases {
		p := paParser(tc.src)
		p.themeRule()
		expectDiags(t, p.diags, tc.want...)
		if len(p.sheet.Tokens) != tc.tokens || !strings.Contains(paMessages(p.diags), tc.msg) || p.peek().text != tc.next {
			t.Errorf("%q: tokens %q, messages %q, next %q", tc.src, paTokens(p.sheet), paMessages(p.diags), p.peek().text)
		}
	}
}
