//ff:func feature=style type=util control=selection
//ff:what tokText — 값에 들어갈 토큰 글(공백은 한 칸, 주석은 빈 글, 그 밖은 원문)
package style

import "github.com/tdewolff/parse/v2/css"

// tokText is the text t contributes to a value: one space for whitespace,
// nothing for a comment, the token itself otherwise.
func tokText(t tok) string {
	switch t.tt {
	case css.WhitespaceToken:
		return " "
	case css.CommentToken:
		return ""
	default:
		return t.text
	}
}
