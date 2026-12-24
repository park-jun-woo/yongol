//ff:func feature=openapi type=util control=sequence
//ff:what firstOf — 문자열 목록의 첫 값(비었으면 "")
package openapi

// firstOf returns the first string of ss, or "".
func firstOf(ss []string) string {
	if len(ss) == 0 {
		return ""
	}
	return ss[0]
}
