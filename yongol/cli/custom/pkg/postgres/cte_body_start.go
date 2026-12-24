//ff:func feature=postgres type=util control=sequence
//ff:what cteBodyStart — WITH 멤버 이름 위치에서 AS 다음 "(" 안 첫 토큰의 오프셋
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// cteBodyStart returns the offset of the first token inside the
// parentheses after AS of the WITH member named at offset (`name [(cols)]
// AS [[NOT] MATERIALIZED] ( body )`).
func cteBodyStart(f *sourceFile, offset int) int {
	as := f.findToken(f.tokenAt(offset), pg.Token_AS)
	open := f.findToken(as, pg.Token_ASCII_40)
	if open >= len(f.tokens) {
		return offset
	}
	first := f.tokenAt(int(f.tokens[open].End))
	if first >= len(f.tokens) {
		return offset
	}
	return int(f.tokens[first].Start)
}
