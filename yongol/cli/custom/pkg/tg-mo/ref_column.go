//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what refColumn — 쿼리 안 열 참조(한정어·이름)가 가리키는 DDL 열, 한정어가 없으면 그 열을 가진 테이블이 하나일 때만
package tgmo

import (
	"strings"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// refColumn returns the DDL column a column reference qual.col of q
// names, or nil. A qualified reference goes through qualTable. An
// unqualified one is resolved only when q has no WITH member, subquery or
// function in FROM (opaque) and exactly one table q references has col.
func refColumn(q *schema.Query, tables []schema.Table, qual, col string, opaque bool) *schema.Column {
	col = strings.ToLower(col)
	if qual != "" {
		if t := qualTable(q, tables, qual); t != nil {
			return t.Column(col)
		}
		return nil
	}
	if opaque || len(q.With) > 0 {
		return nil
	}
	var out *schema.Column
	for _, t := range refTables(q, tables) {
		c := t.Column(col)
		if c != nil && out != nil {
			return nil
		}
		if c != nil {
			out = c
		}
	}
	return out
}
