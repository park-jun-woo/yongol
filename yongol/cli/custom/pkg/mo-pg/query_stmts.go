//ff:func feature=mopg type=util control=iteration dimension=1
//ff:what queryStmts — 쿼리의 주 문장과 WITH 멤버 문장 전부
package mopg

import "github.com/park-jun-woo/yongol/pkg/schema"

// queryStmts returns the main statement of q followed by its WITH
// members' statements.
func queryStmts(q schema.Query) []schema.QueryStmt {
	out := []schema.QueryStmt{q.Stmt}
	for _, c := range q.With {
		out = append(out, c.Stmt)
	}
	return out
}
