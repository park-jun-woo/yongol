//ff:func feature=generate type=util control=iteration dimension=2
//ff:what writeQueries — 쓰기 쿼리 이름 집합(본문이나 WITH 멤버가 INSERT·UPDATE·DELETE)
package generate

import (
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// writeQueries returns the names of the sqlc queries of every database
// that write: the main statement or a WITH member is not a SELECT (the
// legacy @post/@put/@delete). A flow that calls one of them through
// yongol/model runs in a transaction.
func writeQueries(dbs map[string]*yongol.Database) map[string]bool {
	out := map[string]bool{}
	for _, d := range dbs {
		for _, q := range d.Queries {
			write := q.Stmt.Kind != schema.StmtSelect
			for _, w := range q.With {
				write = write || w.Stmt.Kind != schema.StmtSelect
			}
			if write {
				out[q.Name] = true
			}
		}
	}
	return out
}
