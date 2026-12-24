//ff:func feature=external type=util control=sequence
//ff:what oneLine — 요약을 Go 주석 한 줄로(공백을 하나로, 200자에서 자름)
package external

import "strings"

// oneLine writes s on one comment line: runs of white space become one
// space, and it is cut at 200 runes ("..." appended).
func oneLine(s string) string {
	rs := []rune(strings.Join(strings.Fields(s), " "))
	if len(rs) > 200 {
		return string(rs[:200]) + "..."
	}
	return string(rs)
}
