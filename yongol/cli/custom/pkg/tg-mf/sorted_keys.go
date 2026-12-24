//ff:func feature=tgmf type=util control=iteration dimension=1
//ff:what sortedKeys — 맵의 키를 정렬해 돌려준다
package tgmf

import "slices"

// sortedKeys returns the keys of m in sorted order.
func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
