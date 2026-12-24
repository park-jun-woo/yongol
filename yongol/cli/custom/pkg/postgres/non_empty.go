//ff:func feature=postgres type=util control=sequence
//ff:what nonEmpty — 빈 문자열이 아니면 그 하나만 담은 목록
package postgres

// nonEmpty returns []string{s}, or nil when s is empty.
func nonEmpty(s string) []string {
	if s == "" {
		return nil
	}
	return []string{s}
}
