//ff:func feature=manifest type=util control=sequence
//ff:what parentPath — 키 경로의 마지막 마디를 뗀다(a.b[0] → a.b, a.b → a)
package manifest

import "strings"

// parentPath drops the last segment of a key path.
func parentPath(p string) string {
	i := strings.LastIndexAny(p, ".[")
	if i < 0 {
		return ""
	}
	return p[:i]
}
