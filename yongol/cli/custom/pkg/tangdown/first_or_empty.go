//ff:func feature=tangdown type=util control=sequence
//ff:what firstOrEmpty — 목록의 첫 원소(없으면 빈 문자열)
package tangdown

// firstOrEmpty returns the first element of s, or "" when s is empty.
func firstOrEmpty(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}
