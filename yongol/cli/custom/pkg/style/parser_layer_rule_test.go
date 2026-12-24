//ff:func feature=style type=test control=iteration dimension=1
//ff:what (*parser).layerRule — @layer components 블록만 읽고 다른 층·층 순서 문장·블록 없음을 @layer 위치에 CSP-003으로 보고하는지 본다
package style

import (
	"strings"
	"testing"
)

func TestParserLayerRule(t *testing.T) {
	cases := []struct {
		src, comps, msg, next string
		want                  []string
	}{
		{"@layer components { .a { @apply p-4; } } x", ".a 1:21 apply@1:26 span=25-36 [p-4]\n", "", " ", nil},
		{"@layer base { h1 { color: red; } } x", "", "@layer base is not in the subset | only @layer components", " ", []string{"CSP-003 1:1"}},
		{"@layer components, base { } x", "", "@layer components, base is not", " ", []string{"CSP-003 1:1"}},
		{"@layer { } x", "", "@layer  is not in the subset", " ", []string{"CSP-003 1:1"}},
		{"@layer \"components\" { } x", "", `@layer "components" is not`, " ", []string{"CSP-003 1:1"}},
		{"@layer theme, base, components; x", "", "@layer without a block is not in the subset", " ", []string{"CSP-003 1:1"}},
		{"@layer components", "", "@layer without a block", "", []string{"CSP-003 1:1"}},
	}
	for _, tc := range cases {
		p := paParser(tc.src)
		p.layerRule()
		expectDiags(t, p.diags, tc.want...)
		if paComponents(p.sheet) != tc.comps || !strings.Contains(paMessages(p.diags), tc.msg) || p.peek().text != tc.next {
			t.Errorf("%q: components %q, messages %q, next %q", tc.src, paComponents(p.sheet), paMessages(p.diags), p.peek().text)
		}
	}
}
