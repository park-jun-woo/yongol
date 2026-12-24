//ff:func feature=hurl type=util control=selection
//ff:what hexDigitValue — 16진 숫자 글자의 값(아니면 -1)
package hurl

// hexDigitValue is the value of the hexadecimal digit c, or -1.
func hexDigitValue(c rune) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}
