//ff:func feature=cli type=util control=iteration dimension=2
//ff:what auditQueries — 모든 DB의 모델 쿼리를 이름으로(이름이 둘 이상이면 어느 것인지 모르므로 뺀다)
package cli

import "github.com/park-jun-woo/yongol/pkg/yongol"

// auditQueries indexes the model queries of every database by name. A
// name written twice (MOV-001) is left out: which query a do runs is then
// ambiguous.
func auditQueries(fs *yongol.Fullstack) map[string]auditQuery {
	out := map[string]auditQuery{}
	count := map[string]int{}
	for name, db := range fs.Databases {
		if db == nil {
			continue
		}
		for i := range db.Queries {
			q := &db.Queries[i]
			count[q.Name]++
			out[q.Name] = auditQuery{Database: name, Tables: db.Tables, Query: q}
		}
	}
	for name, n := range count {
		if n > 1 {
			delete(out, name)
		}
	}
	return out
}
