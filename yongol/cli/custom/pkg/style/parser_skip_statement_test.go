//ff:func feature=style type=test control=iteration dimension=1
//ff:what (*parser).skipStatement — 머리와 뒤따르는 블록(중첩 포함)을 건너뛰고 } 나 끝에서는 멈추는지 본다
package style

import "testing"

func TestParserSkipStatement(t *testing.T) {
	cases := []struct {
		src, next string
		want      []string
	}{
		{"a b; c", " ", nil},
		{"a { b { } } c", " ", nil},
		{"a (;) { ; } c", " ", nil},
		{"a } c", "}", nil},
		{"} c", "}", nil},
		{"a\n  { b", "", []string{"CSP-002 2:3"}},
		{"", "", nil},
	}
	for _, tc := range cases {
		p := paParser(tc.src)
		p.skipStatement()
		expectDiags(t, p.diags, tc.want...)
		if got := p.peek().text; got != tc.next {
			t.Errorf("skipStatement(%q) stopped at %q, want %q", tc.src, got, tc.next)
		}
	}
}
