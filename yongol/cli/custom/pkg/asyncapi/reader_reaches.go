//ff:func feature=asyncapi type=util control=iteration dimension=2
//ff:what reader.reaches — n에서 같은 값에 적용되는 스키마만 따라가 target에 다시 닿는가
package asyncapi

import (
	"slices"

	"gopkg.in/yaml.v3"
)

func (r *reader) reaches(n, target *yaml.Node, seen map[*yaml.Node]bool) bool {
	if next := r.component(n); next != nil {
		if next == target {
			return true
		}
		if seen[next] {
			return false
		}
		seen[next] = true
		return r.reaches(next, target, seen)
	}
	for _, e := range entries(n) {
		if !slices.Contains(sameValueKeywords, e.key.Value) {
			continue
		}
		if slices.ContainsFunc(subschemas(e), func(sub entry) bool { return r.reaches(sub.val, target, seen) }) {
			return true
		}
	}
	return false
}
