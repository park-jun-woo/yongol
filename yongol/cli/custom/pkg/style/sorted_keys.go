//ff:func feature=style type=util control=sequence
//ff:what sortedKeys — 맵 키를 정렬해 돌려준다
package style

import "slices"

// sortedKeys returns the keys of m in order.
func sortedKeys[V any](m map[string]V) []string {
	return slices.Sorted(mapsKeys(m))
}
