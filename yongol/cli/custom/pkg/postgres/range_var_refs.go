//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what rangeVarRefs — RangeVar 목록을 테이블 참조 목록으로
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// rangeVarRefs converts table references in order.
func rangeVarRefs(f *sourceFile, rvs []*pg.RangeVar) []schema.TableRef {
	var out []schema.TableRef
	for _, rv := range rvs {
		out = append(out, *queryTableRef(f, rv))
	}
	return out
}
