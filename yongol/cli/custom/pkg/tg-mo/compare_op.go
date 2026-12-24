//ff:func feature=tgmo type=util control=sequence
//ff:what compareOp — 연산자 이름이 비교(=, <>, !=, <, >, <=, >=)인가
package tgmo

import (
	"slices"

	pg "github.com/pganalyze/pg_query_go/v6"
)

// compareOp reports whether the operator name of an A_Expr is a plain
// comparison, whose parameter side sqlc types after the column side.
func compareOp(name []*pg.Node) bool {
	return len(name) == 1 && slices.Contains([]string{"=", "<>", "!=", "<", ">", "<=", ">="}, name[0].GetString_().GetSval())
}
