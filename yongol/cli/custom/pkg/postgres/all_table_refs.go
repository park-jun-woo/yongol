//ff:func feature=postgres type=parser control=sequence
//ff:what allTableRefs — 문장 트리 전체의 테이블 참조(RangeVar)를 원문 순으로 모은다
package postgres

import (
	"cmp"
	"slices"

	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// allTableRefs lists every table reference in the statement: FROM, JOIN,
// DML targets, subqueries and WITH members, sorted by position.
func allTableRefs(f *sourceFile, n *pg.Node) []schema.TableRef {
	var rvs []*pg.RangeVar
	collectRangeVars(n.ProtoReflect(), &rvs)
	slices.SortStableFunc(rvs, func(a, b *pg.RangeVar) int { return cmp.Compare(a.Location, b.Location) })
	return rangeVarRefs(f, rvs)
}
