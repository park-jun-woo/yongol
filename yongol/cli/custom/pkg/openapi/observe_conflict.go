//ff:func feature=openapi type=util control=iteration dimension=1
//ff:what observeConflict — 꼴이 맞는 관측 항목이 앞 항목과 메서드·경로가 같거나 paths의 경로와 부딪치는 까닭(없으면 "")
package openapi

import "fmt"

// observeConflict says why the well-formed item at index i clashes with an
// earlier item (seen, method and path to index; it is recorded there) or
// with one of the document's path keys, or "" when it does not.
func observeConflict(item map[string]any, i int, seen map[string]int, keys []string) string {
	p := item["path"].(string)
	route := fmt.Sprintf("%s %s", item["method"], p)
	if first, ok := seen[route]; ok {
		return fmt.Sprintf("repeats %s of item %d", route, first)
	}
	seen[route] = i
	for _, key := range keys {
		if pathCovers(key, p) {
			return fmt.Sprintf("path %s falls on the path %s the document already declares", p, key)
		}
	}
	return ""
}
