//ff:func feature=huoa type=util control=sequence
//ff:what splitPath — 경로를 "/"로 나눈 segment(빈 segment는 뺀다)
package huoa

import "strings"

// splitPath splits p at "/" and drops empty segments, so "/a//b/" and
// "a/b" are the same two segments.
func splitPath(p string) []string {
	return strings.FieldsFunc(p, func(r rune) bool { return r == '/' })
}
