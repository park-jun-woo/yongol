//ff:func feature=style type=test control=iteration dimension=1
//ff:what (*parser).statement — at-rule은 넘기고, 짝 없는 닫는 괄호는 CSP-002, 그 밖은 CSP-003으로 보고하고 건너뛰는지 본다
package style

import (
	"strings"
	"testing"
)

func TestParserStatement(t *testing.T) {
	cases := []struct {
		src, msg, next string
		want           []string
	}{
		{"@import \"a\"; x", "", " ", nil},
		{"} x", "unmatched }", " ", []string{"CSP-002 1:1"}},
		{"] x", "unmatched ]", " ", []string{"CSP-002 1:1"}},
		{") x", "unmatched )", " ", []string{"CSP-002 1:1"}},
		{"a b; c", "top-level rule is not in the subset", " ", []string{"CSP-003 1:1"}},
		{"h1 { color: red; } c", "declare tokens in @theme", " ", []string{"CSP-003 1:1"}},
		{"{ } c", "top-level rule", " ", []string{"CSP-003 1:1"}},
	}
	for _, tc := range cases {
		p := paParser(tc.src)
		p.statement()
		expectDiags(t, p.diags, tc.want...)
		if !strings.Contains(paMessages(p.diags), tc.msg) || p.peek().text != tc.next {
			t.Errorf("%q: messages %q, next %q, want %q and next %q", tc.src, paMessages(p.diags), p.peek().text, tc.msg, tc.next)
		}
	}
}
