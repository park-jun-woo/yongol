//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what qualTable — 열 한정어(별칭·테이블 이름)가 가리키는 DDL 테이블, 갈래가 둘 이상이거나 WITH 멤버면 nil
package tgmo

import (
	"strings"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// qualTable returns the DDL table the column qualifier qual names in q:
// a table reference aliased qual, or one named qual without an alias.
// It is nil when qual is a WITH member, names no DDL table, or names two
// different tables (the same alias reused in a subquery).
func qualTable(q *schema.Query, tables []schema.Table, qual string) *schema.Table {
	if cteNamed(q, qual) {
		return nil
	}
	var out *schema.Table
	for _, r := range q.Tables {
		if !strings.EqualFold(r.Alias, qual) && (r.Alias != "" || !strings.EqualFold(r.Name, qual)) {
			continue
		}
		t := tableNamed(tables, r.Schema, r.Name)
		if t == nil || (out != nil && out != t) {
			return nil
		}
		out = t
	}
	return out
}
