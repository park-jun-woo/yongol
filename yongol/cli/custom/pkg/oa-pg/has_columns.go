//ff:func feature=oapg type=util control=iteration dimension=2
//ff:what hasColumns — 테이블들 가운데 하나가 이름들을 모두 열로 가졌는지
package oapg

import "github.com/park-jun-woo/yongol/pkg/schema"

// hasColumns reports whether one of tables has a column for every name
// of names.
func hasColumns(tables []schema.Table, names []string) bool {
	for _, t := range tables {
		all := true
		for _, n := range names {
			if _, ok := columnOf(t, n); !ok {
				all = false
				break
			}
		}
		if all {
			return true
		}
	}
	return false
}
