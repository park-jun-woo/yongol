//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what sortedKeys — 집합의 원소를 정렬해서
package tgmo

import "slices"

// sortedKeys returns the members of set in sorted order.
func sortedKeys(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
