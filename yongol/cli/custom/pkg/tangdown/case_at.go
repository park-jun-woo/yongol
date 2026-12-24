//ff:type feature=tangdown type=model
//ff:what caseAt — 사안 하나와 그것을 선언한 문서(전이 도달 계산용 사안 색인의 값)
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// caseAt is one case and the document declaring it, the value of the
// case index (Set.caseIndex) the transition reach walks.
type caseAt struct {
	Doc  *Document
	Case ast.Case
}
