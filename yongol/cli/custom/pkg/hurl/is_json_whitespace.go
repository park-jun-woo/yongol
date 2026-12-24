//ff:func feature=hurl type=util control=sequence
//ff:what isJSONWhitespace — JSON 공백(공백, 탭, \n, \r)인지
package hurl

// isJSONWhitespace reports whether c is JSON whitespace.
func isJSONWhitespace(c rune) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}
