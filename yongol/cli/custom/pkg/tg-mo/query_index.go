//ff:func feature=tgmo type=util control=iteration dimension=2
//ff:what queryIndex — 모든 DB의 모델 쿼리를 이름으로(DB 이름 순, 같은 이름은 처음 것)
package tgmo

import (
	"slices"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// queryIndex indexes the model queries of every database by name. Names
// are unique over every database (MOV-001); a repeated name keeps the
// first in database name order, as the generator does.
func queryIndex(queries map[string][]schema.Query) map[string]*schema.Query {
	dbs := make([]string, 0, len(queries))
	for db := range queries {
		dbs = append(dbs, db)
	}
	slices.Sort(dbs)
	out := map[string]*schema.Query{}
	for _, db := range dbs {
		for i := range queries[db] {
			q := &queries[db][i]
			if out[q.Name] == nil {
				out[q.Name] = q
			}
		}
	}
	return out
}
