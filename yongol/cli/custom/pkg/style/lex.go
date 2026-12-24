//ff:func feature=style type=parser control=iteration dimension=1
//ff:what lex — tdewolff CSS 어휘 분석기로 원문 전체를 오프셋 붙은 토큰 열로 나눈다
package style

import (
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

// lex splits src into CSS Syntax Level 3 tokens with the tdewolff lexer.
// Whitespace and comments are kept, so offsets add up to the source.
func lex(src []byte) []tok {
	l := css.NewLexer(parse.NewInputBytes(src))
	var toks []tok
	off := 0
	for {
		tt, data := l.Next()
		if tt == css.ErrorToken {
			return toks
		}
		toks = append(toks, tok{tt: tt, text: string(data), off: off})
		off += len(data)
	}
}
