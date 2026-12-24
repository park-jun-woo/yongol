//ff:func feature=oapg type=util control=iteration dimension=1
//ff:what columnOf — 테이블에서 이름이 같은 열을 찾는다
package oapg

import "github.com/park-jun-woo/yongol/pkg/schema"

// columnOf returns the column of t named name.
func columnOf(t schema.Table, name string) (schema.Column, bool) {
	for _, c := range t.Columns {
		if c.Name == name {
			return c, true
		}
	}
	return schema.Column{}, false
}
