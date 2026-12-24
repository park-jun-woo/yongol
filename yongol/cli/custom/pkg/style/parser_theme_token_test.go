//ff:func feature=style type=test control=iteration dimension=1
//ff:what (*parser).themeToken — --name: value; 를 나눠 토큰으로 넣고 :없음·블록 값·값 없음을 이름 위치에 CSP-005로 보고하는지 본다
package style

import (
	"strings"
	"testing"
)

func TestParserThemeToken(t *testing.T) {
	cases := []struct {
		src, tokens, msg, next string
		want                   []string
	}{
		{"--color-a: red; x", "--color-a ns=color key=a sub= reset=false value=\"red\" 1:1 value@1:12\n", "", " ", nil},
		{"--color-*: initial;", "--color-* ns=color key=* sub= reset=true value=\"initial\" 1:1 value@1:12\n", "", "", nil},
		{"--*: initial", "--* ns=* key=* sub= reset=true value=\"initial\" 1:1 value@1:6\n", "", "", nil},
		{"--font-sans /*c*/ :\n  a,  /*d*/\n  b }", "--font-sans ns=font key=sans sub= reset=false value=\"a, b\" 1:1 value@2:3\n", "", "}", nil},
		{"--x: 1;", "--x ns= key=x sub= reset=false value=\"1\" 1:1 value@1:6\n", "", "", nil},
		{"--color-a red; x", "", "--color-a has no ':' | write --color-a: value;", " ", []string{"CSP-005 1:1"}},
		{"--color-* initial;", "", "--color-* has no ':'", "", []string{"CSP-005 1:1"}},
		{"--color-a: { red } ;", "", "--color-a has a block value", " ", []string{"CSP-005 1:1"}},
		{"--color-a: ; x", "", "--color-a has no value", " ", []string{"CSP-005 1:1"}},
		{"--color-a: /* c */ }", "", "--color-a has no value", "}", []string{"CSP-005 1:1"}},
		{"--color-a:", "", "--color-a has no value", "", []string{"CSP-005 1:1"}},
	}
	for _, tc := range cases {
		p := paParser(tc.src)
		p.themeToken()
		expectDiags(t, p.diags, tc.want...)
		if paTokens(p.sheet) != tc.tokens || !strings.Contains(paMessages(p.diags), tc.msg) || p.peek().text != tc.next {
			t.Errorf("%q: tokens %q, messages %q, next %q", tc.src, paTokens(p.sheet), paMessages(p.diags), p.peek().text)
		}
	}
}
