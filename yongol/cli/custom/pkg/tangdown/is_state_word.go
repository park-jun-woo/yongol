//ff:func feature=tangdown type=util control=sequence
//ff:what isStateWord — 상태 이름 꼴(비어 있지 않고 공백·화살표 없음)인가
package tangdown

import "strings"

// isStateWord reports whether s can name a state in a transition case
// name: not empty, no blanks, no arrow.
func isStateWord(s string) bool {
	return s != "" && !strings.ContainsAny(s, " \t→")
}
