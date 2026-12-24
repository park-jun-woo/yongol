//ff:func feature=hurl type=util control=sequence
//ff:what isSpace — 공백 또는 탭인지(Hurl의 sp)
package hurl

// isSpace reports whether c is a Hurl space: ' ' or '\t'.
func isSpace(c rune) bool {
	return c == ' ' || c == '\t'
}
