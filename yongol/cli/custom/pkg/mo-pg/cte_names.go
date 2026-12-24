//ff:func feature=mopg type=util control=iteration dimension=1
//ff:what cteNames — 쿼리의 WITH 멤버 이름 집합
package mopg

import "github.com/park-jun-woo/yongol/pkg/schema"

// cteNames returns the names of the WITH members of q: a table reference
// with one of these names (and no schema) is the member, not a table.
func cteNames(q schema.Query) map[string]bool {
	names := map[string]bool{}
	for _, c := range q.With {
		names[c.Name] = true
	}
	return names
}
