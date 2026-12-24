//ff:func feature=oapg type=util control=iteration dimension=1
//ff:what checkIns — 테이블의 CHECK (열 IN (...)) 가운데 그 열의 것의 값 목록들
package oapg

import "github.com/park-jun-woo/yongol/pkg/schema"

// checkIns returns the value lists of the CHECK (col IN (...))
// constraints of t on column col, column-level or table-level.
func checkIns(t schema.Table, col string) [][]string {
	var out [][]string
	for _, ck := range t.Checks {
		if ck.Column == col && len(ck.Values) > 0 {
			out = append(out, ck.Values)
		}
	}
	return out
}
