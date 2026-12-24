//ff:func feature=hurl type=util control=sequence
//ff:what isBase64Char — base64 글자(A-Z a-z 0-9 + /)인지
package hurl

// isBase64Char reports whether c is a base64 alphabet character.
func isBase64Char(c rune) bool {
	return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || isDigit(c) || c == '+' || c == '/'
}
