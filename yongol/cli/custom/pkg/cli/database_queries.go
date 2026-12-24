//ff:func feature=cli type=util control=iteration dimension=1
//ff:what databaseQueries — ParseAll이 읽은 DB별 모델 쿼리(DB 폴더 이름 → 쿼리). 쿼리가 있는 DB가 없으면 nil
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// databaseQueries maps the folder name of every database that has a
// model query to its queries, as the cross checks want them. A database
// without models is left out, so mo-pg does not judge its tables. A
// project with no query gives nil.
func databaseQueries(fs *yongol.Fullstack) map[string][]schema.Query {
	var out map[string][]schema.Query
	for name, db := range fs.Databases {
		if db == nil || len(db.Queries) == 0 {
			continue
		}
		if out == nil {
			out = map[string][]schema.Query{}
		}
		out[name] = db.Queries
	}
	return out
}
