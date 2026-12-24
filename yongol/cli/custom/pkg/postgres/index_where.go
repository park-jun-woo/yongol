//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what indexWhere — 키 목록 뒤 괄호 깊이 0의 WHERE부터 문장 끝까지의 술어 원문
package postgres

import (
	"strings"

	pg "github.com/pganalyze/pg_query_go/v6"
)

// indexWhere returns the source text of a partial index predicate: what
// follows the first WHERE at parenthesis depth 0 after token from, up to
// the statement end.
func indexWhere(f *sourceFile, from, end int) string {
	depth := 0
	for i := from + 1; i < len(f.tokens) && int(f.tokens[i].Start) < end; i++ {
		t := f.tokens[i]
		if depth == 0 && t.Token == pg.Token_WHERE {
			return strings.TrimSpace(f.text[t.End:end])
		}
		depth += parenDelta(t)
	}
	return ""
}
