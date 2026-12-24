//ff:func feature=postgres type=util control=sequence
//ff:what isComment — 토큰이 SQL 주석(-- 또는 /* */)인지
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// isComment reports whether t is a `--` or `/* */` comment token.
func isComment(t *pg.ScanToken) bool {
	return t.Token == pg.Token_SQL_COMMENT || t.Token == pg.Token_C_COMMENT
}
