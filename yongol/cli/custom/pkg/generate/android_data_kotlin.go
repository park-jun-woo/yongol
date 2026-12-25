//ff:func feature=generate type=util control=iteration dimension=1
//ff:what androidData.Kotlin — 문자열을 Kotlin 문자열 리터럴로($ 보간, 따옴표, 제어 문자를 막는다)
package generate

import (
	"fmt"
	"strings"
)

// Kotlin is s as a Kotlin string literal, in source files and Gradle
// scripts. A '$' does not start a string template.
func (androidData) Kotlin(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\' || r == '$':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r < 0x20 || r >= 0x7f && r < 0xa0 || r == 0x2028 || r == 0x2029:
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
