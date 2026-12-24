//ff:func feature=tgpg type=util control=iteration dimension=1
//ff:what stateValues — 같은 이름 테이블들에서 kebab 이름이 key인 열의 enum CHECK 값 집합(없으면 false)
package tgpg

import "github.com/park-jun-woo/yongol/pkg/schema"

// stateValues returns the values the enum CHECKs (column IN (...)) of
// the column whose kebab name is key allow, over every table in defs.
// ok is false when no such CHECK exists: the column is then not judged.
func stateValues(defs []schema.Table, key string) (map[string]bool, bool) {
	set := map[string]bool{}
	found := false
	for _, d := range defs {
		vals, ok := enumValues(d, key)
		for _, v := range vals {
			set[v] = true
		}
		found = found || ok
	}
	return set, found
}
