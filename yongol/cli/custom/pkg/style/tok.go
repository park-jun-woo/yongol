//ff:type feature=style type=model
//ff:what tok — CSS 어휘 토큰 하나(종류, 원문, 바이트 오프셋)
package style

import "github.com/tdewolff/parse/v2/css"

// tok is one token of the tdewolff CSS lexer with its byte offset. The
// lexer is lossless: the texts of all tokens concatenate to the source.
type tok struct {
	tt   css.TokenType
	text string
	off  int
}
