//ff:func feature=openapi type=util control=iteration dimension=1
//ff:what observeItemProblem — x-yongol-observe 항목 하나가 {method, path, kind, auth} 꼴이 아닌 까닭(맞으면 ""): 모르는 키, 빠진 키, 정해지지 않은 값, wss의 메서드, 경로
package openapi

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// observeItemProblem says why item is not an x-yongol-observe route, or ""
// when it is: a mapping with exactly method, path, kind and auth, each a
// string of its own list (observeValues) or a static path, and GET for wss.
func observeItemProblem(item any) string {
	m, ok := item.(map[string]any)
	if !ok {
		return "must be a mapping with method, path, kind and auth"
	}
	values := observeValues()
	for _, key := range slices.Sorted(maps.Keys(m)) {
		if values[key] == nil && key != "path" {
			return fmt.Sprintf("has the unknown key %q", key)
		}
	}
	for _, key := range []string{"method", "kind", "auth"} {
		if v, _ := m[key].(string); !slices.Contains(values[key], v) {
			return key + " must be one of " + strings.Join(values[key], ", ")
		}
	}
	if m["kind"] == "wss" && m["method"] != "GET" {
		return "kind wss takes method GET only"
	}
	p, ok := m["path"].(string)
	if !ok {
		return "path must be a string"
	}
	return observePathProblem(p)
}
