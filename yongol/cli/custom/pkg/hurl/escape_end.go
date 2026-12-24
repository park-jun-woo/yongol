//ff:func feature=hurl type=util control=sequence
//ff:what escapeEnd — pattern[i]의 "\"로 시작하는 이스케이프의 마지막 바이트 위치(\p{..} \x{..} \b{..}는 "}"까지)
package hurl

import "strings"

// escapeEnd returns the index of the last byte of the escape that starts
// with the backslash at i: "}" for \p{..}, \P{..}, \x{..}, \b{..} and
// \B{..}, otherwise the byte after the backslash.
func escapeEnd(pattern string, i int) int {
	if i+2 < len(pattern) && strings.IndexByte("pPxbB", pattern[i+1]) >= 0 && pattern[i+2] == '{' {
		if k := strings.IndexByte(pattern[i+2:], '}'); k >= 0 {
			return i + 2 + k
		}
	}
	return i + 1
}
