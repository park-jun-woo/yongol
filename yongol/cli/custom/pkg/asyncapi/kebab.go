//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what kebab — 속성 이름을 맥락 키로(user_id·UserID·userId → user-id). 생성 코드 convert.KebabName과 같은 규칙
package asyncapi

import (
	"strings"
	"unicode"
)

func kebab(s string) string {
	var b strings.Builder
	rs := []rune(s)
	for i, c := range rs {
		if c == '_' || c == ' ' {
			c = '-'
		}
		if unicode.IsUpper(c) && wordStart(rs, i) {
			b.WriteByte('-')
		}
		b.WriteRune(unicode.ToLower(c))
	}
	return b.String()
}
