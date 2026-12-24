//ff:func feature=style type=test control=iteration dimension=1
//ff:what badToken — 닫히지 않은 주석·문자열, 잘못된 url(), NUL만 문제로 보고 나머지는 ""인지 본다
package style

import (
	"testing"

	"github.com/tdewolff/parse/v2/css"
)

func TestBadToken(t *testing.T) {
	cases := []struct {
		tt         css.TokenType
		text, want string
	}{
		{css.CommentToken, "/* x */", ""},
		{css.CommentToken, "/**/", ""},
		{css.CommentToken, "/*/", "comment is not closed by */"},
		{css.CommentToken, "/**", "comment is not closed by */"},
		{css.CommentToken, "/* x", "comment is not closed by */"},
		{css.BadStringToken, "\"x\n", "string is not closed on its line"},
		{css.BadURLToken, "url(a b)", "malformed url()"},
		{css.DelimToken, "\x00", "NUL byte"},
		{css.DelimToken, "*", ""},
		{css.IdentToken, "\x00", ""},
		{css.StringToken, `"x"`, ""},
	}
	for _, tc := range cases {
		if got := badToken(tok{tt: tc.tt, text: tc.text}); got != tc.want {
			t.Errorf("badToken(%v %q) = %q, want %q", tc.tt, tc.text, got, tc.want)
		}
	}
}
