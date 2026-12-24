//ff:func feature=style type=test control=iteration dimension=1
//ff:what (*parser).componentStatement — 빈 ; 는 건너뛰고 첫 @apply만 읽으며 둘째 @apply·다른 문장은 CSP-007로 건너뛰는지 본다
package style

import (
	"strings"
	"testing"
)

func TestParserComponentStatement(t *testing.T) {
	cases := []struct {
		src     string
		applied bool
		utils   string
		msg     string
		next    string
		want    []string
	}{
		{"; x", false, "", "", " ", nil},
		{"@apply p-4; x", false, "p-4", "", " ", nil},
		{"@APPLY p-4 }", false, "p-4", "", "}", nil},
		{"@apply m-2; x", true, "", "second @apply in component .btn | put every utility in one @apply", " ", []string{"CSP-007 1:1"}},
		{"color: red; x", false, "", "component .btn has a statement other than @apply", " ", []string{"CSP-007 1:1"}},
		{"&:hover { @apply p-2; } x", false, "", "has a statement other than @apply", " ", []string{"CSP-007 1:1"}},
		{"@media print { } x", true, "", "has a statement other than @apply", " ", []string{"CSP-007 1:1"}},
	}
	for _, tc := range cases {
		p := paParser(tc.src)
		p.comp = &Component{Name: "btn", applyEnd: boolInt(tc.applied)}
		p.componentStatement()
		expectDiags(t, p.diags, tc.want...)
		got := strings.TrimSpace(strings.ReplaceAll(paUtilities(p.comp.Utilities), "\n", ""))
		if !strings.HasPrefix(got, tc.utils) || tc.utils == "" && got != "" || !strings.Contains(paMessages(p.diags), tc.msg) || p.peek().text != tc.next {
			t.Errorf("%q: utilities %q, messages %q, next %q", tc.src, got, paMessages(p.diags), p.peek().text)
		}
	}
}
