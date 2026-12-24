//ff:func feature=style type=test control=iteration dimension=1
//ff:what (*parser).block — { 다음 문장마다 item을 부르되 공백·} ·끝에서는 부르지 않고, 닫히지 않으면 { 위치에 CSP-002를 보고하는지 본다
package style

import (
	"strings"
	"testing"
)

func TestParserBlock(t *testing.T) {
	cases := []struct {
		src        string
		start      int
		seen, next string
		want       []string
	}{
		{"{ a /*c*/ b } c", 0, "a b", " ", nil},
		{"{}c", 0, "", "c", nil},
		{"x\n{ }", 2, "", "", nil},
		{"{ a", 0, "a", "", []string{"CSP-002 1:1"}},
		{"x\n  {", 2, "", "", []string{"CSP-002 2:3"}},
	}
	for _, tc := range cases {
		p := paParser(tc.src)
		p.i = tc.start
		var seen []string
		p.block(func(p *parser) { seen = append(seen, p.peek().text); p.i++ })
		expectDiags(t, p.diags, tc.want...)
		if strings.Join(seen, " ") != tc.seen || p.peek().text != tc.next {
			t.Errorf("block(%q): items %q, next %q; want %q, %q", tc.src, seen, p.peek().text, tc.seen, tc.next)
		}
	}
}
