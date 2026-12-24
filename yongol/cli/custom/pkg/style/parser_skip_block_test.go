//ff:func feature=style type=test control=iteration dimension=1
//ff:what (*parser).skipBlock — 현재 { 부터 짝 맞는 } 까지 건너뛰고, 닫히지 않으면 그 { 위치에 CSP-002를 보고하는지 본다
package style

import "testing"

func TestParserSkipBlock(t *testing.T) {
	cases := []struct {
		src   string
		start int
		next  string
		want  []string
	}{
		{"{ a { } } b", 0, " ", nil},
		{"{}b", 0, "b", nil},
		{"{ ) ] } b", 0, " ", nil},
		{"{ a", 0, "", []string{"CSP-002 1:1"}},
		{"x\n  { y { }", 2, "", []string{"CSP-002 2:3"}},
	}
	for _, tc := range cases {
		p := paParser(tc.src)
		p.i = tc.start
		p.skipBlock()
		expectDiags(t, p.diags, tc.want...)
		if p.peek().text != tc.next {
			t.Errorf("skipBlock(%q) stopped at %q, want %q", tc.src, p.peek().text, tc.next)
		}
	}
}
