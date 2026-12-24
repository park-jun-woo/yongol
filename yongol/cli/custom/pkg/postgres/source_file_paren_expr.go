//ff:func feature=postgres type=util control=sequence
//ff:what sourceFile.parenExpr — offset 이후 첫 괄호 안의 원문(CHECK ( … ) 식)
package postgres

import (
	"math"

	pg "github.com/pganalyze/pg_query_go/v6"
)

// parenExpr returns the source text inside the first parenthesised group
// at or after offset, without the outer parentheses.
func (f *sourceFile) parenExpr(offset int) string {
	return f.exprAfter(offset, pg.Token_ASCII_40, math.MaxInt)
}
