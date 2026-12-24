//ff:func feature=style type=test control=iteration dimension=1
//ff:what bracketDelta — 여는 ( [ 함수 토큰은 +1, 닫는 ) ] 는 -1, 중괄호를 포함한 나머지는 0인지 본다
package style

import (
	"testing"

	"github.com/tdewolff/parse/v2/css"
)

func TestBracketDelta(t *testing.T) {
	cases := []struct {
		tt   css.TokenType
		want int
	}{
		{css.LeftParenthesisToken, 1},
		{css.LeftBracketToken, 1},
		{css.FunctionToken, 1},
		{css.RightParenthesisToken, -1},
		{css.RightBracketToken, -1},
		{css.LeftBraceToken, 0},
		{css.RightBraceToken, 0},
		{css.IdentToken, 0},
	}
	for _, tc := range cases {
		if got := bracketDelta(tok{tt: tc.tt}); got != tc.want {
			t.Errorf("bracketDelta(%v) = %d, want %d", tc.tt, got, tc.want)
		}
	}
}
