//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what convertQueries — 파일의 문장마다 name 주석이 붙은 쿼리를 만든다(앞 문장 이름은 진단 문구에 쓴다)
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// convertQueries converts every statement of a query file in order and
// checks that the last one is terminated by ";".
func convertQueries(qf *queryFile, stmts []*pg.RawStmt) []schema.Query {
	var out []schema.Query
	prev := ""
	for _, raw := range stmts {
		q, ok := convertQuery(qf, raw, prev)
		prev = ""
		if ok {
			out = append(out, q)
			prev = q.Name
		}
	}
	reportMissingSemicolon(qf, stmts)
	return out
}
