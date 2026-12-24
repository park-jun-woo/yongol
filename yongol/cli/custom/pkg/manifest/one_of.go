//ff:func feature=manifest type=util control=iteration dimension=1
//ff:what oneOf — 값이 허용 목록 중 하나인지
package manifest

// oneOf reports whether s equals one of allowed.
func oneOf(s string, allowed ...string) bool {
	for _, a := range allowed {
		if s == a {
			return true
		}
	}
	return false
}
