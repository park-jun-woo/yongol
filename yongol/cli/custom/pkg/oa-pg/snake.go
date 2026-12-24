//ff:func feature=oapg type=util control=iteration dimension=1
//ff:what snake — PascalCase 이름을 snake_case로(BuildingTransaction → building_transaction, TOTPSetting → totp_setting)
package oapg

import (
	"strings"
	"unicode"
)

// snake turns a PascalCase name into snake_case: a word starts at an
// upper-case letter after a lower-case letter or digit, and at the last
// upper-case letter of a run that a lower-case letter follows (TOTPSetting
// → totp_setting).
func snake(name string) string {
	r := []rune(name)
	var b strings.Builder
	for i, c := range r {
		lowerBefore := i > 0 && (unicode.IsLower(r[i-1]) || unicode.IsDigit(r[i-1]))
		runEnd := i > 0 && unicode.IsUpper(r[i-1]) && i+1 < len(r) && unicode.IsLower(r[i+1])
		if unicode.IsUpper(c) && (lowerBefore || runEnd) {
			b.WriteByte('_')
		}
		b.WriteRune(unicode.ToLower(c))
	}
	return b.String()
}
