//ff:func feature=style type=test control=iteration dimension=1
//ff:what braceDelta — { 는 +1, } 는 -1, 다른 괄호를 포함한 나머지는 0인지 본다
package style

import (
	"testing"

	"github.com/tdewolff/parse/v2/css"
)

func TestBraceDelta(t *testing.T) {
	cases := []struct {
		tt   css.TokenType
		want int
	}{
		{css.LeftBraceToken, 1},
		{css.RightBraceToken, -1},
		{css.LeftParenthesisToken, 0},
		{css.RightBracketToken, 0},
		{css.FunctionToken, 0},
	}
	for _, tc := range cases {
		if got := braceDelta(tc.tt); got != tc.want {
			t.Errorf("braceDelta(%v) = %d, want %d", tc.tt, got, tc.want)
		}
	}
}
