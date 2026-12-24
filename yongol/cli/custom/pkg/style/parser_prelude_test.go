//ff:func feature=style type=test control=iteration dimension=1
//ff:what (*parser).prelude — 괄호 밖 첫 ; { } 나 끝까지 모으고 ;만 소비하는지, 닫는 괄호가 깊이를 음수로 만들지 않는지 본다
package style

import (
	"fmt"
	"testing"
)

func TestParserPrelude(t *testing.T) {
	cases := []struct{ src, want string }{
		{"a b;c", `a| |b end=Semicolon";"@3 i=4`},
		{"a {", `a|  end=LeftBrace"{"@2 i=2`},
		{"a }", `a|  end=RightBrace"}"@2 i=2`},
		{"f(a;b) [c{] ;", `f(|a|;|b|)| |[|c|{|]|  end=Semicolon";"@12 i=12`},
		{"(a}) ;", `(|a|}|)|  end=Semicolon";"@5 i=6`},
		{") a;", `)| |a end=Semicolon";"@3 i=4`},
		{"]] {", `]|]|  end=LeftBrace"{"@3 i=3`},
		{"a", `a end=Error""@1 i=1`},
		{"", ` end=Error""@0 i=0`},
		{";", ` end=Semicolon";"@0 i=1`},
	}
	for _, tc := range cases {
		p := paParser(tc.src)
		toks, end := p.prelude()
		if got := fmt.Sprintf("%s end=%v%q@%d i=%d", paTexts(toks), end.tt, end.text, end.off, p.i); got != tc.want {
			t.Errorf("prelude(%q) = %s, want %s", tc.src, got, tc.want)
		}
	}
}
