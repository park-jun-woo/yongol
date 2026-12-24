//ff:func feature=style type=util control=sequence
//ff:what unquote — CSS 문자열 토큰의 앞뒤 따옴표를 뗀다
package style

// unquote drops the quotes around a CSS string token. Escapes are kept as
// written: paths and names of the subset do not need them.
func unquote(s string) string {
	return s[1 : len(s)-1]
}
