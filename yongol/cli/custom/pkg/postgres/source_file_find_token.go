//ff:func feature=postgres type=util control=iteration dimension=1
//ff:what sourceFile.findToken — from 번 토큰부터 주어진 종류의 첫 토큰 번호(없으면 토큰 수)
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// findToken returns the index of the first token of kind at or after
// index from, or len(f.tokens) when there is none.
func (f *sourceFile) findToken(from int, kind pg.Token) int {
	for i := from; i < len(f.tokens); i++ {
		if f.tokens[i].Token == kind {
			return i
		}
	}
	return len(f.tokens)
}
