//ff:func feature=csst type=util control=iteration dimension=1
//ff:what endsIn — 글에 s가 나오고 바로 뒤 글자가 [A-Za-z0-9_-]가 아닌 곳이 있는지(유틸리티·var() 이름 끝)
package csst

import "strings"

// endsIn reports whether s occurs in text with no letter, digit, _ or -
// right after it: s ends a utility or a variable name there (bg-primary,
// bg-primary/90, var(--color-primary)) rather than being the start of a
// longer one (bg-primary-hover).
func endsIn(text, s string) bool {
	for i := 0; s != ""; {
		j := strings.Index(text[i:], s)
		if j < 0 {
			return false
		}
		end := i + j + len(s)
		if end == len(text) || !classByte(text[end]) {
			return true
		}
		i += j + 1
	}
	return false
}
