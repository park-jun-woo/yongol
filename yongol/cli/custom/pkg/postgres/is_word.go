//ff:func feature=postgres type=util control=sequence
//ff:what isWord — 토큰이 식별자 또는 키워드인지
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// isWord reports whether t is an identifier (quoted or not) or a keyword.
func isWord(t *pg.ScanToken) bool {
	return t.Token == pg.Token_IDENT || t.KeywordKind != pg.KeywordKind_NO_KEYWORD
}
