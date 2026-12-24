//ff:func feature=style type=parser control=selection
//ff:what badToken — 어휘 오류 토큰(닫히지 않은 주석·문자열, 잘못된 url, NUL)의 메시지
package style

import (
	"strings"

	"github.com/tdewolff/parse/v2/css"
)

// badToken returns what is lexically wrong with t, or "" when nothing is.
func badToken(t tok) string {
	switch {
	case t.tt == css.CommentToken && (len(t.text) < 4 || !strings.HasSuffix(t.text, "*/")):
		return "comment is not closed by */"
	case t.tt == css.BadStringToken || t.tt == css.StringToken && (len(t.text) < 2 || t.text[len(t.text)-1] != t.text[0]):
		return "string is not closed on its line"
	case t.tt == css.BadURLToken:
		return "malformed url()"
	case t.tt == css.DelimToken && t.text == "\x00":
		return "NUL byte"
	default:
		return ""
	}
}
