//ff:func feature=manifest type=util control=iteration dimension=1
//ff:what sortedKeys — 문자열 키 맵의 키를 정렬해 돌려준다(진단 순서를 결정적으로)
package manifest

import "sort"

// sortedKeys returns the keys of m in sorted order.
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
