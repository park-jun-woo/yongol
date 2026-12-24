//ff:func feature=manifest type=util control=sequence
//ff:what isURL — 경로 자리에 적힌 값이 URL(스킴://, //호스트, data:)인가
package manifest

import "strings"

// isURL reports whether p is a URL rather than a file path: scheme://,
// a protocol-relative //host, or a data: URI.
func isURL(p string) bool {
	return strings.Contains(p, "://") || strings.HasPrefix(p, "//") || strings.HasPrefix(p, "data:")
}
