//ff:func feature=postgres type=util control=sequence
//ff:what isZeroConst — 식이 상수 0(정수 0, 문자열 '0', ::type 캐스트 포함)인지
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"
)

// isZeroConst reports whether n is the constant 0, cast or not. The
// string '0' counts: PostgreSQL coerces it to 0 for an integer column.
func isZeroConst(n *pg.Node) bool {
	if tc := n.GetTypeCast(); tc != nil {
		n = tc.GetArg()
	}
	c := n.GetAConst()
	if c == nil {
		return false
	}
	text, ok := constText(c)
	return ok && text == "0"
}
