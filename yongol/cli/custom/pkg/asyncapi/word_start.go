//ff:func feature=asyncapi type=util control=sequence
//ff:what wordStart — rs[i](대문자)가 새 낱말을 시작하는가(소문자·숫자 뒤, 또는 소문자 앞의 약어 끝)
package asyncapi

import (
	"strings"
	"unicode"
)

func wordStart(rs []rune, i int) bool {
	if i == 0 || strings.ContainsRune("_- ", rs[i-1]) {
		return false
	}
	return unicode.IsLower(rs[i-1]) || unicode.IsDigit(rs[i-1]) || (i+1 < len(rs) && unicode.IsLower(rs[i+1]))
}
