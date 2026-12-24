//ff:func feature=tangdown type=rule control=selection
//ff:what Document.checkingProblem — 다른 문서 판정 노드 하나가 관문 패턴(흐름 문서, 자원 문서 패키지 .., 관문 사안의 일반 규칙, 맞는 거절)을 어기면 문구
package tangdown

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// checkingProblem returns why the cross-document checking node n of case
// c breaks the gate pattern (GRAMMAR.md), or "": only flow documents
// check other documents, through an alias of the resource documents'
// package "..", as a general rule
// of a gate case whose general rules are all checks of that kind
// (permission, transition or a general shared case), and the case is
// the negated condition of rejections with the matching status
// (gateUseProblem; any status for a general shared case).
func (d *Document) checkingProblem(c ast.Case, n ast.Node, kind CaseKind) string {
	p, _ := d.seePath(n.Checking.Alias)
	gate, ok := d.gateKind(c)
	switch {
	case d.Kind != KindFlow:
		return "only a flow document checks another document"
	case pathClass(p) != classDoc:
		return fmt.Sprintf("alias %q is not the resource documents' package (..)", n.Checking.Alias)
	case n.Role != ast.GeneralRule:
		return "a cross-document check is a general rule of its gate case"
	case !ok || gate != kind:
		return fmt.Sprintf("case %q mixes it with other general rules; a gate case has only cross-document checks of one kind (permission, transition or general) as general rules", c.Name)
	default:
		return d.gateUseProblem(c.Name, gateCode(kind))
	}
}
