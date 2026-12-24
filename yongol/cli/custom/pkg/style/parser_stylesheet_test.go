//ff:func feature=style type=test control=iteration dimension=1
//ff:what (*parser).stylesheet — 최상위 문장을 원문 끝까지 읽고 문장 사이 공백·주석을 건너뛰는지 본다
package style

import "testing"

func TestParserStylesheet(t *testing.T) {
	cases := []struct {
		src     string
		imports int
		want    []string
	}{
		{"", 0, nil},
		{"  /* only comments */\n", 0, nil},
		{"  @import \"a\";\n /* c */ x;\n@import \"b\";", 2, []string{"CSP-003 2:10"}},
		{"} ] )", 0, []string{"CSP-002 1:1", "CSP-002 1:3", "CSP-002 1:5"}},
	}
	for _, tc := range cases {
		p := paParser(tc.src)
		p.stylesheet()
		expectDiags(t, p.diags, tc.want...)
		if len(p.sheet.Imports) != tc.imports || p.i != len(p.toks) {
			t.Errorf("%q: %d imports, stopped at %d of %d tokens", tc.src, len(p.sheet.Imports), p.i, len(p.toks))
		}
	}
}
