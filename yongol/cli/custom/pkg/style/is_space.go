//ff:func feature=style type=util control=sequence
//ff:what isSpace — 공백·주석 토큰인가(문법에 뜻이 없는 토큰)
package style

import "github.com/tdewolff/parse/v2/css"

// isSpace reports whether t carries no grammar: whitespace or a comment.
func isSpace(t tok) bool {
	return t.tt == css.WhitespaceToken || t.tt == css.CommentToken
}
