//ff:func feature=tangdown type=util control=sequence
//ff:what transitionName — 사안 이름 "A → B"를 from, to로 가른다(꼴이 아니면 false)
package tangdown

import "strings"

// arrow separates the states of a transition case name.
const arrow = " → "

// transitionName splits a case name "From → To" (one space, U+2192, one
// space) into its states. Both states must be non-empty words without
// blanks or arrows.
func transitionName(name string) (string, string, bool) {
	from, to, ok := strings.Cut(name, arrow)
	if !ok || !isStateWord(from) || !isStateWord(to) {
		return "", "", false
	}
	return from, to, true
}
