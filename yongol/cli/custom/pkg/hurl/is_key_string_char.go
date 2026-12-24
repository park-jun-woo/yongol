//ff:func feature=hurl type=util control=sequence
//ff:what isKeyStringChar — 키 글자인지(글자, 숫자, _ - . [ ] @ $)
package hurl

import "strings"

// isKeyStringChar reports whether c may appear unescaped in a key string.
func isKeyStringChar(c rune) bool {
	return isAlphanumeric(c) || strings.ContainsRune("_-.[]@$", c)
}
