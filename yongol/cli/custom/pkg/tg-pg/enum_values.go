//ff:func feature=tgpg type=util control=iteration dimension=1
//ff:what enumValues — 테이블에서 kebab 이름이 key인 열의 enum CHECK(col IN (...)) 값들(없으면 false)
package tgpg

import "github.com/park-jun-woo/yongol/pkg/schema"

// enumValues returns the values of the enum CHECKs (column IN (...)) of
// t on the column whose kebab name is key, in source order. ok is false
// when t has no such CHECK.
func enumValues(t schema.Table, key string) ([]string, bool) {
	var vals []string
	ok := false
	for _, c := range t.Checks {
		if len(c.Values) > 0 && kebab(c.Column) == key {
			vals, ok = append(vals, c.Values...), true
		}
	}
	return vals, ok
}
