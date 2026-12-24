//ff:func feature=external type=util control=iteration dimension=1
//ff:what kebabName — 이름을 소문자 kebab-case로(user_id·UserID·userId → user-id), 생성 백엔드 convert.KebabName과 같은 규칙
package external

import (
	"strings"
	"unicode"
)

// kebabName writes s in lower kebab-case with the rule of the generated
// backend's convert.KebabName (and of the generated client's kebab): '_',
// '-' and ' ' become '-', and an upper case letter that starts a word gets
// a '-' before it (UserID → user-id, HTTPServer → http-server).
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
