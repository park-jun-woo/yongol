//ff:func feature=huoa type=util control=iteration dimension=1
//ff:what matchRoute — Hurl 경로 segment가 OpenAPI 경로 틀에 맞는지와 맞은 글자 segment 수(경로 맞춤의 유일한 정의)
package huoa

import "strings"

// matchRoute is the one definition of matching a concrete Hurl path to an
// OpenAPI route template (codes.yaml, header): the same number of
// segments, and each route segment a whole path parameter or the same
// literal text. A path segment holding a placeholder matches only a
// parameter. It returns how many literal segments matched, so the most
// specific route can win (bestRoute).
func matchRoute(route string, segs []string) (int, bool) {
	parts := splitPath(route)
	if len(parts) != len(segs) {
		return 0, false
	}
	n := 0
	for i, p := range parts {
		if isParam(p) {
			continue
		}
		if strings.Contains(segs[i], "{{") || segs[i] != p {
			return 0, false
		}
		n++
	}
	return n, true
}
