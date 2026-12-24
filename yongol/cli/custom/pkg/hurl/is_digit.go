//ff:func feature=hurl type=util control=sequence
//ff:what isDigit — ASCII 숫자인지
package hurl

// isDigit reports whether c is an ASCII digit.
func isDigit(c rune) bool {
	return c >= '0' && c <= '9'
}
