//ff:func feature=style type=util control=selection
//ff:what braceDelta — 중괄호 깊이 변화({ +1, } -1)
package style

import "github.com/tdewolff/parse/v2/css"

// braceDelta is +1 for "{", -1 for "}", 0 otherwise.
func braceDelta(tt css.TokenType) int {
	switch tt {
	case css.LeftBraceToken:
		return 1
	case css.RightBraceToken:
		return -1
	default:
		return 0
	}
}
