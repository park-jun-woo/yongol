//ff:func feature=hurl type=util control=sequence
//ff:what isAlphanumeric — 유니코드 글자나 숫자인지(Rust char::is_alphanumeric)
package hurl

import "unicode"

// isAlphanumeric reports whether c is a Unicode letter or number.
func isAlphanumeric(c rune) bool {
	return unicode.IsLetter(c) || unicode.IsNumber(c)
}
