//ff:func feature=style type=test control=iteration dimension=1
//ff:what endsPrelude — ; { } 만 문장 머리를 끝내는지 본다
package style

import (
	"testing"

	"github.com/tdewolff/parse/v2/css"
)

func TestEndsPrelude(t *testing.T) {
	cases := []struct {
		tt   css.TokenType
		want bool
	}{
		{css.SemicolonToken, true},
		{css.LeftBraceToken, true},
		{css.RightBraceToken, true},
		{css.RightParenthesisToken, false},
		{css.ColonToken, false},
		{css.ErrorToken, false},
	}
	for _, tc := range cases {
		if got := endsPrelude(tc.tt); got != tc.want {
			t.Errorf("endsPrelude(%v) = %t, want %t", tc.tt, got, tc.want)
		}
	}
}
