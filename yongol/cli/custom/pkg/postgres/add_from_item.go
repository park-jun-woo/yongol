//ff:func feature=postgres type=parser control=selection
//ff:what addFromItem — FROM 항목 하나의 테이블을 덧붙인다(JOIN은 양쪽으로 내려간다)
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// addFromItem appends the tables of one FROM item: a table, or both sides
// of a JOIN. Subqueries and table functions name no table here; their
// tables are in Query.Tables.
func addFromItem(f *sourceFile, n *pg.Node, out []schema.TableRef) []schema.TableRef {
	switch it := n.GetNode().(type) {
	case *pg.Node_RangeVar:
		return append(out, *queryTableRef(f, it.RangeVar))
	case *pg.Node_JoinExpr:
		return addFromItem(f, it.JoinExpr.Rarg, addFromItem(f, it.JoinExpr.Larg, out))
	}
	return out
}
