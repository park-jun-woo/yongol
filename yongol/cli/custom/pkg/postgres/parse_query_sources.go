//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what parseQuerySources — 파일마다 쿼리를 만들어 모으고 같은 이름은 첫 쿼리만 남긴 뒤 쿼리마다 검사한다(checkQueries)
package postgres

import (
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseQuerySources converts every source in order and drops a query
// whose name an earlier query already uses, as sqlc does, then checks
// every kept query (checkQueries).
func parseQuerySources(srcs []source) ([]schema.Query, []diagnostic.Diagnostic) {
	var queries []schema.Query
	var diags []diagnostic.Diagnostic
	for _, s := range srcs {
		q, d := parseQuerySource(s)
		queries = append(queries, q...)
		diags = append(diags, d...)
	}
	queries, d := dedupeQueries(queries)
	diags = append(diags, d...)
	return queries, append(diags, checkQueries(queries)...)
}
