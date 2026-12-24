//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what alwaysOneRow — 늘 행 하나를 돌려주는 SELECT인가(FROM·WHERE 없음, 또는 GROUP BY·HAVING 없는 집계만)
package tgmo

import "github.com/park-jun-woo/yongol/pkg/schema"

// alwaysOneRow reports whether q is a SELECT that returns exactly one row
// whatever the data: one with no FROM and no WHERE at the top level
// (SELECT COALESCE((SELECT email …), 'none')), or one whose result columns are all
// aggregates with no GROUP BY or HAVING (SELECT count(*) FROM t WHERE …).
// Its result is never nil, so there is nothing to reject.
func alwaysOneRow(q *schema.Query) bool {
	if q.Stmt.Kind != schema.StmtSelect || q.Stmt.SetOp != "" || len(q.Stmt.Columns) == 0 {
		return false
	}
	words := topLevelWords(q.SQL)
	if !words["from"] && !words["where"] {
		return true
	}
	if words["group"] || words["having"] {
		return false
	}
	for _, c := range q.Stmt.Columns {
		if !aggregateExpr(c.Expr) {
			return false
		}
	}
	return true
}
