//ff:func feature=generate type=util control=iteration dimension=1
//ff:what kebabName — 이름을 소문자 kebab-case로(user_id·UserID·userId → user-id), 생성 convert.KebabName과 같은 규칙
package generate

import (
	"strings"
	"unicode"
)

// kebabName writes s in lower kebab-case with the same rule as the
// generated convert.KebabName: '_', '-' and ' ' become '-', and an upper
// case letter that starts a word (wordStart) gets a '-' before it
// (UserID → user-id, HTTPServer → http-server).
func kebabName(s string) string {
	var b strings.Builder
	rs := []rune(s)
	for i, r := range rs {
		switch {
		case r == '_' || r == '-' || r == ' ':
			b.WriteByte('-')
		case unicode.IsUpper(r) && wordStart(rs, i):
			b.WriteByte('-')
			b.WriteRune(unicode.ToLower(r))
		case unicode.IsUpper(r):
			b.WriteRune(unicode.ToLower(r))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
