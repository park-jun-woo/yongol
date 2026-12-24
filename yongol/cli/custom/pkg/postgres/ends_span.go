//ff:func feature=postgres type=util control=selection
//ff:what endsSpan — 괄호 깊이 0에서 목록 요소를 끝내는 토큰(, ) ;)인지
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// endsSpan reports whether t ends a list element: a ",", ")" or ";" at
// parenthesis depth 0.
func endsSpan(t *pg.ScanToken, depth int) bool {
	if depth != 0 {
		return false
	}
	switch t.Token {
	case pg.Token_ASCII_44, pg.Token_ASCII_41, pg.Token_ASCII_59:
		return true
	}
	return false
}
