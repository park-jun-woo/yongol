//ff:func feature=manifest type=util control=sequence
//ff:what stringOr — 선언된 문자열, 비었으면 기본값
package manifest

// stringOr returns s, or def when s is empty.
func stringOr(s, def string) string {
	if s == "" {
		return def
	}
	return s
}
