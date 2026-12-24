//ff:func feature=pgmf type=util control=iteration dimension=1
//ff:what hasColumn — 테이블 정의들 중 하나라도 이름이 name인 열을 가지는지
package pgmf

import "github.com/park-jun-woo/yongol/pkg/schema"

// hasColumn reports whether some table of defs has a column named name.
func hasColumn(defs []schema.Table, name string) bool {
	for _, t := range defs {
		if _, ok := columnOf(t, name); ok {
			return true
		}
	}
	return false
}
