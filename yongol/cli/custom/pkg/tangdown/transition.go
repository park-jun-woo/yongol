//ff:type feature=tangdown type=model
//ff:what Transition — 자원 문서의 상태 전이 하나(테이블, 상태 열, from, to, 위치)
package tangdown

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Transition is one state transition declared by a resource document: a
// case named "From → To" whose general rule tests Table.Column == From.
type Transition struct {
	Table  string
	Column string
	From   string
	To     string
	Pos    diagnostic.Pos
}
