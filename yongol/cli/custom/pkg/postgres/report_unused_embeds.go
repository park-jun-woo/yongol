//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what reportUnusedEmbeds — 결과 열로 읽히지 않은 sqlc.embed 호출을 진단한다
package postgres

import "github.com/park-jun-woo/yongol/pkg/schema"

// reportUnusedEmbeds reports every sqlc.embed call that is not an item of
// a query's (or WITH member's) SELECT or RETURNING list, where sqlc reads
// it.
func reportUnusedEmbeds(qf *queryFile) {
	for _, r := range qf.refs {
		if r.embed && !qf.embeds[r.start] {
			qf.report(r.start, schema.CodeQueryParam, "sqlc.embed("+r.name+") is only read as an item of a SELECT or RETURNING list")
		}
	}
}
