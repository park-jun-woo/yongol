//ff:func feature=pgmf type=util control=iteration dimension=2
//ff:what checkValues — 테이블 정의들에서 이름이 column인 열의 enum CHECK(col IN (...)) 값 집합(없으면 false)
package pgmf

import "github.com/park-jun-woo/yongol/pkg/schema"

// checkValues returns the values the enum CHECKs (column IN (...)) on the
// column named column allow, over every table of defs. judged is false
// when no such CHECK exists or column is empty.
func checkValues(defs []schema.Table, column string) (allowed map[string]bool, judged bool) {
	var vals []string
	for _, t := range defs {
		for _, c := range t.Checks {
			if column != "" && c.Column == column && len(c.Values) > 0 {
				vals, judged = append(vals, c.Values...), true
			}
		}
	}
	allowed = map[string]bool{}
	for _, v := range vals {
		allowed[v] = true
	}
	return allowed, judged
}
