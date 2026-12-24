//ff:func feature=hurl type=util control=selection
//ff:what charRangeMessage — 문자 범위 오류: \p{..}(Go가 모르는 유니코드 이름)·집합 연산(--, &&, ~~)은 "", 아니면 Rust 문구
package hurl

import "strings"

// charRangeMessage words an invalid class range. Go also reports unknown
// Unicode classes ("\p{Letter}") and Rust's class set operations ("--",
// "&&", "~~") this way; the Rust crate knows more of both, so those are
// accepted.
func charRangeMessage(expr string) string {
	switch {
	case strings.HasPrefix(expr, `\p`), strings.HasPrefix(expr, `\P`):
		return ""
	case strings.Contains(expr, "--"), strings.Contains(expr, "&&"), strings.Contains(expr, "~~"):
		return ""
	}
	return "invalid character class range, the start must be <= the end"
}
