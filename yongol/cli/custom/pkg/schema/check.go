//ff:type feature=schema type=model
//ff:what Check — CHECK 제약(식 원문, IN 목록이면 열과 값)
package schema

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Check is one CHECK constraint, column-level or table-level.
type Check struct {
	Name string // constraint name; empty when unnamed
	Expr string // expression source text inside CHECK ( ... )

	// Column and Values are set when the expression is exactly
	// `column IN (literal, ...)`: the enum form. Values keep source order.
	Column string
	Values []string

	Pos diagnostic.Pos
}
