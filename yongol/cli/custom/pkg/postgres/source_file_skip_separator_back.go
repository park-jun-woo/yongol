//ff:func feature=postgres type=util control=sequence
//ff:what sourceFile.skipSeparatorBack — 토큰이 , 또는 ;이면 그 앞 비주석 토큰으로 물러선다
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// skipSeparatorBack returns i, or the non-comment token before it when
// token i is a "," or ";" that closes the element the comment trails.
func (f *sourceFile) skipSeparatorBack(i int) int {
	t := f.tokens[i].Token
	if (t == pg.Token_ASCII_44 || t == pg.Token_ASCII_59) && f.prevToken(i) >= 0 {
		return f.prevToken(i)
	}
	return i
}
