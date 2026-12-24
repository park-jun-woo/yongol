//ff:func feature=tangdown type=util control=sequence
//ff:what keyList — 키 집합을 정렬해 {a, b} 글로 쓴다
package tangdown

import (
	"maps"
	"slices"
	"strings"
)

// keyList writes a key set as {a, b} in sorted order.
func keyList(keys map[string]bool) string {
	return "{" + strings.Join(slices.Sorted(maps.Keys(keys)), ", ") + "}"
}
