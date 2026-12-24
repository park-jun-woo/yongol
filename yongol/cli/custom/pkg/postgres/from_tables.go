//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what fromTables — FROM 목록 항목에서 테이블 참조를 원문 순으로 모은다(JOIN 안까지, 하위 질의 제외)
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// fromTables lists the tables of a FROM (or USING) list.
func fromTables(f *sourceFile, items []*pg.Node) []schema.TableRef {
	var out []schema.TableRef
	for _, n := range items {
		out = addFromItem(f, n, out)
	}
	return out
}
