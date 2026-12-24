//ff:func feature=postgres type=parser control=selection
//ff:what sqlcRefAt — i번 토큰에서 시작하는 sqlc 표기($N, @x, sqlc.*)와 다음 토큰 번호
package postgres

import (
	"strings"

	pg "github.com/pganalyze/pg_query_go/v6"
)

// sqlcRefAt reports the sqlc reference that starts at token i, if any,
// and the index of the token after it.
func sqlcRefAt(f *sourceFile, i int) (sqlcRef, int, bool) {
	t := f.tokens[i]
	switch {
	case t.Token == pg.Token_PARAM:
		return positionalRef(f, t), i + 1, true
	case t.Token == pg.Token_Op:
		return atRef(f, i)
	case isWord(t) && strings.EqualFold(f.text[t.Start:t.End], "sqlc"):
		return callRef(f, i)
	}
	return sqlcRef{}, i + 1, false
}
