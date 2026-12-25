//ff:func feature=generate type=util control=iteration dimension=1
//ff:what iosProject.Quote — 문자열을 Swift 문자열 리터럴로 적는다. 역슬래시를 이스케이프하므로 보간이 일어나지 않는다
package generate

import (
	"fmt"
	"strings"
	"unicode"
)

// Quote returns s as a Swift string literal. A backslash is escaped, so
// nothing in s interpolates. Without control characters the result is a
// quoted string of project.pbxproj as well.
func (iosProject) Quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case unicode.IsControl(r) || r == '\u2028' || r == '\u2029':
			fmt.Fprintf(&b, `\u{%X}`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
