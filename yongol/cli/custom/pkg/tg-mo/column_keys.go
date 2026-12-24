//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what columnKeys — :one 결과 열 목록의 맥락 키 집합(열 하나면 값 그대로라 빈 집합, *·embed·이름 없는 식이 있으면 모름)
package tgmo

import "github.com/park-jun-woo/yongol/pkg/schema"

// columnKeys returns the keys of the map a :one query with result
// columns cols writes: the kebab names of the AS aliases or column
// names. A single non-star column is written as the value itself, so it
// has no keys. ok is false when a column is *, t.*, sqlc.embed or an
// unnamed expression: the keys are then not known from the query.
func columnKeys(cols []schema.ResultColumn) (map[string]bool, bool) {
	keys := map[string]bool{}
	if len(cols) == 1 && !cols[0].Star {
		return keys, true
	}
	for _, c := range cols {
		name := c.Alias
		if name == "" {
			name = c.Column
		}
		if c.Star || name == "" {
			return nil, false
		}
		keys[kebabName(name)] = true
	}
	return keys, len(cols) > 0
}
