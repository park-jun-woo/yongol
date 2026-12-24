//ff:func feature=hurl type=util control=sequence
//ff:what isOptionNameChar — 옵션 이름 글자(ASCII 글자·숫자, - . _)인지
package hurl

// isOptionNameChar reports whether c may appear in an option name. '_' is
// read too (no option has one) so "max_redirs" gets a "Did you mean".
func isOptionNameChar(c rune) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || isDigit(c) || c == '-' || c == '.' || c == '_'
}
