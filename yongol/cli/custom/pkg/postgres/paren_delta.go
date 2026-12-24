//ff:func feature=postgres type=util control=selection
//ff:what parenDelta — 토큰이 괄호 깊이를 얼마나 바꾸는지(( [ 는 +1, ) ] 는 -1, 그 밖은 0)
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// parenDelta is +1 for "(" and "[", -1 for ")" and "]", and 0 for any
// other token. Brackets count so that the "," of ARRAY[1, 2] or a[1:2]
// never ends a list element.
func parenDelta(t *pg.ScanToken) int {
	switch t.Token {
	case pg.Token_ASCII_40, pg.Token_ASCII_91:
		return 1
	case pg.Token_ASCII_41, pg.Token_ASCII_93:
		return -1
	}
	return 0
}
