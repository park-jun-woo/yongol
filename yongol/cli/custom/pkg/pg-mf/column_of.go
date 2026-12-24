//ff:func feature=pgmf type=util control=iteration dimension=1
//ff:what columnOf — 테이블에서 이름이 name인 열(없으면 false)
package pgmf

import "github.com/park-jun-woo/yongol/pkg/schema"

// columnOf returns the column of t named name, as the DDL folds it.
func columnOf(t schema.Table, name string) (schema.Column, bool) {
	for _, c := range t.Columns {
		if c.Name == name {
			return c, true
		}
	}
	return schema.Column{}, false
}
