//ff:func feature=style type=test control=sequence
//ff:what parser.componentItem — @layer components 안 빈 ; 는 조용히 넘긴다(@theme·컴포넌트 본문과 같다)
package style

import "testing"

func TestParserComponentItemSemicolon(t *testing.T) {
	s := mustParse(t, "@import \"tailwindcss\";\n@layer components {\n  ;\n  .a { @apply p-4; };\n}\n")
	if len(s.Components) != 1 || s.Components[0].Name != "a" {
		t.Fatalf("components = %+v", s.Components)
	}
	p := &parser{sheet: &Sheet{src: []byte(";"), lines: []int{0}}, toks: lex([]byte(";"))}
	p.componentItem()
	if p.i != 1 || len(p.diags) != 0 {
		t.Errorf("i = %d, diags = %v", p.i, p.diags)
	}
}
