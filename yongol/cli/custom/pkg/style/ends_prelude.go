//ff:func feature=style type=util control=selection
//ff:what endsPrelude — 깊이 0에서 문장 머리를 끝내는 토큰인가(; { })
package style

import "github.com/tdewolff/parse/v2/css"

// endsPrelude reports whether tt ends a statement prelude at depth 0.
func endsPrelude(tt css.TokenType) bool {
	switch tt {
	case css.SemicolonToken, css.LeftBraceToken, css.RightBraceToken:
		return true
	default:
		return false
	}
}
