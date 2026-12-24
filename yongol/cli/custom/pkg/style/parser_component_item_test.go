//ff:func feature=style type=test control=iteration dimension=1
//ff:what (*parser).componentItem — 한 클래스 선택자 규칙을 컴포넌트로 넣고 규칙 아님·복합 선택자·@apply 없음을 선택자 위치에 보고하는지 본다
package style

import (
	"strings"
	"testing"
)

func TestParserComponentItem(t *testing.T) {
	cases := []struct {
		src, comps, msg, next string
		want                  []string
	}{
		{"\n  .btn { @apply p-4 m-2; } x", ".btn 2:3 apply@2:10 span=10-25 [p-4 m-2]\n", "", " ", nil},
		{".btn; x", "", "statement in @layer components is not a component rule", " ", []string{"CSP-007 1:1"}},
		{".btn }", "", "not a component rule", "}", []string{"CSP-007 1:1"}},
		{".a .b { @apply p-4; } x", "", `component selector ".a .b" is not one class`, " ", []string{"CSP-006 1:1"}},
		{"{ @apply p-4; } x", "", "component selector (none) is not one class", " ", []string{"CSP-006 1:1"}},
		{".btn { } x", ".btn 1:1 apply@0:0 span=0-0 []\n", "component .btn has no @apply", " ", []string{"CSP-007 1:1"}},
		{".btn { color: red; }", ".btn 1:1 apply@0:0 span=0-0 []\n", "has a statement other than @apply", "", []string{"CSP-007 1:8", "CSP-007 1:1"}},
	}
	for _, tc := range cases {
		p := paParser(tc.src)
		p.skipSpace()
		p.componentItem()
		expectDiags(t, p.diags, tc.want...)
		if paComponents(p.sheet) != tc.comps || !strings.Contains(paMessages(p.diags), tc.msg) || p.peek().text != tc.next {
			t.Errorf("%q: components %q, messages %q, next %q", tc.src, paComponents(p.sheet), paMessages(p.diags), p.peek().text)
		}
	}
}
