//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what refTables — 쿼리가 참조하는 DDL 테이블(원문 순, 같은 것은 하나, WITH 멤버·DDL에 없는 것은 뺌)
package tgmo

import (
	"slices"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// refTables returns the DDL tables of tables that q references anywhere,
// in source order and once each. WITH members and names the DDL does not
// have are left out.
func refTables(q *schema.Query, tables []schema.Table) []*schema.Table {
	var out []*schema.Table
	for _, r := range q.Tables {
		t := tableNamed(tables, r.Schema, r.Name)
		if t == nil || cteNamed(q, r.Name) || slices.Contains(out, t) {
			continue
		}
		out = append(out, t)
	}
	return out
}
