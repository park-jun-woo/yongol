//ff:func feature=style type=test control=iteration dimension=1
//ff:what isSpace — 공백과 주석만 문법이 없는 토큰으로 보는지 본다
package style

import (
	"testing"

	"github.com/tdewolff/parse/v2/css"
)

func TestIsSpace(t *testing.T) {
	cases := []struct {
		tt   css.TokenType
		want bool
	}{
		{css.WhitespaceToken, true},
		{css.CommentToken, true},
		{css.IdentToken, false},
		{css.SemicolonToken, false},
		{css.ErrorToken, false},
	}
	for _, tc := range cases {
		if got := isSpace(tok{tt: tc.tt}); got != tc.want {
			t.Errorf("isSpace(%v) = %t, want %t", tc.tt, got, tc.want)
		}
	}
}
