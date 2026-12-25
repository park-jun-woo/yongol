//ff:func feature=cli type=util control=iteration dimension=1
//ff:what auditTargetTable — 쓰기 대상이 가리키는 DDL 테이블(스키마 없으면 public, 다른 데이터베이스를 붙인 이름이거나 없으면 nil)
package cli

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// auditTargetTable returns the table of tables rv names, or nil. The
// parser has folded both names, so they are compared as they are.
func auditTargetTable(tables []schema.Table, rv *pg.RangeVar) *schema.Table {
	name := rv.GetSchemaname()
	if name == "" {
		name = "public"
	}
	for i := range tables {
		if rv.GetCatalogname() == "" && tables[i].Schema == name && tables[i].Name == rv.GetRelname() {
			return &tables[i]
		}
	}
	return nil
}
