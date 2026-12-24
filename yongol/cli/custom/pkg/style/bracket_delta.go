//ff:func feature=style type=util control=selection
//ff:what bracketDelta — 토큰이 괄호 깊이를 얼마나 바꾸는가(여는 ( [ 함수는 +1, 닫는 ) ] 는 -1)
package style

import "github.com/tdewolff/parse/v2/css"

// bracketDelta is +1 for an opening parenthesis, bracket or function token,
// -1 for a closing parenthesis or bracket, 0 otherwise.
func bracketDelta(t tok) int {
	switch t.tt {
	case css.LeftParenthesisToken, css.LeftBracketToken, css.FunctionToken:
		return 1
	case css.RightParenthesisToken, css.RightBracketToken:
		return -1
	default:
		return 0
	}
}
