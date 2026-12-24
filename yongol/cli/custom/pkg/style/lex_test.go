//ff:func feature=style type=test control=iteration dimension=1
//ff:what lex — 공백·주석까지 남기고 토큰마다 바이트 위치를 매기며 글을 이으면 원문이 되는지 본다
package style

import (
	"fmt"
	"strings"
	"testing"
)

func TestLex(t *testing.T) {
	cases := []struct{ src, want string }{
		{"", ""},
		{".a{}", `Delim"."@0 Ident"a"@1 LeftBrace"{"@2 RightBrace"}"@3`},
		{"é /*c*/x", `Ident"é"@0 Whitespace" "@2 Comment"/*c*/"@3 Ident"x"@8`},
		{"--c-*: 1;", `CustomPropertyName"--c-"@0 Delim"*"@4 Colon":"@5 Whitespace" "@6 Number"1"@7 Semicolon";"@8`},
		{"@apply px-0.5", `AtKeyword"@apply"@0 Whitespace" "@6 Ident"px-0"@7 Number".5"@11`},
	}
	for _, tc := range cases {
		toks := lex([]byte(tc.src))
		var got []string
		for _, k := range toks {
			got = append(got, fmt.Sprintf("%v%q@%d", k.tt, k.text, k.off))
		}
		if strings.Join(got, " ") != tc.want {
			t.Errorf("lex(%q) = %s, want %s", tc.src, strings.Join(got, " "), tc.want)
		}
		if joined := strings.ReplaceAll(paTexts(toks), "|", ""); joined != tc.src {
			t.Errorf("lex(%q) texts join to %q", tc.src, joined)
		}
	}
}
