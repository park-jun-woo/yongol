//ff:func feature=style type=test control=iteration dimension=1
//ff:what (*parser).importRule — `@import "<path>";`만 Imports에 넣고 블록·url()·옵션·; 없음을 CSP-004/CSP-002로 보고하는지 본다
package style

import (
	"fmt"
	"strings"
	"testing"
)

func TestParserImportRule(t *testing.T) {
	cases := []struct {
		src, imports, msg, next string
		want                    []string
	}{
		{`@import "tailwindcss"; x`, "[tailwindcss@1:1]", "", " ", nil},
		{`@import /*a*/ '../style.css' /*b*/;`, "[../style.css@1:1]", "", "", nil},
		{`@import "x.css" { a } b`, "[]", "@import has a block", " ", []string{"CSP-004 1:1"}},
		{`@import url(x.css);`, "[]", "one quoted path and no options", "", []string{"CSP-004 1:1"}},
		{`@import "x.css" layer(base);`, "[]", "one quoted path", "", []string{"CSP-004 1:1"}},
		{`@import "a" "b";`, "[]", "one quoted path", "", []string{"CSP-004 1:1"}},
		{`@import;`, "[]", "one quoted path", "", []string{"CSP-004 1:1"}},
		{`@import "x.css"`, "[]", "@import is not closed by ;", "", []string{"CSP-002 1:1"}},
		{`@import "x.css" }`, "[]", "@import is not closed by ;", "}", []string{"CSP-002 1:1"}},
	}
	for _, tc := range cases {
		p := paParser(tc.src)
		p.importRule()
		expectDiags(t, p.diags, tc.want...)
		var got []string
		for _, im := range p.sheet.Imports {
			got = append(got, fmt.Sprintf("%s@%d:%d", im.Path, im.Pos.Line, im.Pos.Col))
		}
		if fmt.Sprintf("[%s]", strings.Join(got, " ")) != tc.imports || !strings.Contains(paMessages(p.diags), tc.msg) || p.peek().text != tc.next {
			t.Errorf("%q: imports %v, messages %q, next %q", tc.src, got, paMessages(p.diags), p.peek().text)
		}
	}
}
