//ff:type feature=schema type=model
//ff:what CTE — WITH 멤버 하나(이름과 문장)
package schema

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// CTE is one member of a WITH clause.
type CTE struct {
	Name string
	Pos  diagnostic.Pos // the name
	Stmt QueryStmt
}
