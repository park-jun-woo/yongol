//ff:func feature=style type=util control=sequence
//ff:what contexts — 두 맥락 맵의 키 합집합(정렬)
package style

import (
	"maps"
	"slices"
)

// contexts returns the union of the variant contexts of a and b in order.
func contexts(a, b map[string]Utility) []string {
	all := maps.Clone(a)
	maps.Copy(all, b)
	return slices.Sorted(maps.Keys(all))
}
