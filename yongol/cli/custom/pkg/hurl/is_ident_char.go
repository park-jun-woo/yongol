//ff:func feature=hurl type=util control=sequence
//ff:what isIdentChar — 변수·함수 이름 글자인지(글자, 숫자, _, -)
package hurl

// isIdentChar reports whether c may appear in a variable or function name.
func isIdentChar(c rune) bool {
	return isAlphanumeric(c) || c == '_' || c == '-'
}
