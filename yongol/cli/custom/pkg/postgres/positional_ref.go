//ff:func feature=postgres type=parser control=sequence
//ff:what positionalRef — PARAM 토큰($N)을 위치 매개변수 참조로
package postgres

import (
	"strconv"

	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// positionalRef converts a `$N` token. The lexer only emits PARAM for "$"
// followed by digits.
func positionalRef(f *sourceFile, t *pg.ScanToken) sqlcRef {
	n, _ := strconv.Atoi(f.text[t.Start+1 : t.End])
	return sqlcRef{style: schema.ParamPositional, start: int(t.Start), end: int(t.End), number: n}
}
