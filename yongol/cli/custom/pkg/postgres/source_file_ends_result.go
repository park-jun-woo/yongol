//ff:func feature=postgres type=util control=selection
//ff:what sourceFile.endsResult — i번 토큰이 결과 목록 뒤에 오는 절 키워드인지(IS DISTINCT FROM의 FROM은 아님)
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// endsResult reports whether token i starts the clause that follows a
// result list: FROM (unless it is IS DISTINCT FROM), INTO, WHERE, GROUP,
// HAVING, WINDOW, ORDER, LIMIT, OFFSET, FETCH, FOR, UNION, INTERSECT,
// EXCEPT, ON (CONFLICT) or RETURNING.
func (f *sourceFile) endsResult(i int) bool {
	switch f.tokens[i].Token {
	case pg.Token_FROM:
		p := f.prevToken(i)
		return p < 0 || f.tokens[p].Token != pg.Token_DISTINCT
	case pg.Token_INTO, pg.Token_WHERE, pg.Token_GROUP_P, pg.Token_HAVING, pg.Token_WINDOW, pg.Token_ORDER,
		pg.Token_LIMIT, pg.Token_OFFSET, pg.Token_FETCH, pg.Token_FOR, pg.Token_UNION, pg.Token_INTERSECT,
		pg.Token_EXCEPT, pg.Token_ON, pg.Token_RETURNING:
		return true
	}
	return false
}
