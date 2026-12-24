//ff:func feature=postgres type=util control=sequence
//ff:what unquote — 'x' 또는 "x"의 내용(겹친 따옴표는 하나로), 꼴이 틀리면 false
package postgres

import "strings"

// unquote returns the content of s quoted with q, a doubled q standing
// for one. ok is false when s is not one quoted literal.
func unquote(s string, q byte) (string, bool) {
	if len(s) < 2 || s[0] != q || s[len(s)-1] != q {
		return "", false
	}
	quote := string(q)
	inner := s[1 : len(s)-1]
	if strings.Contains(strings.ReplaceAll(inner, quote+quote, ""), quote) {
		return "", false
	}
	return strings.ReplaceAll(inner, quote+quote, quote), true
}
