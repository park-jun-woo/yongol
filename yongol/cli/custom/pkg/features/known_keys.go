//ff:func feature=features type=parser control=iteration dimension=1
//ff:what knownKeys — 필드 표의 키 이름을 정렬해 돌려준다
package features

import "sort"

// knownKeys lists the keys of a field index in sorted order.
func knownKeys(fields map[string]int) []string {
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
