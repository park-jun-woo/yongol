//ff:func feature=tangdown type=rule control=selection
//ff:what Document.aliasGateProblem — do 조건 `별칭`.`사안`이 관문 꼴(흐름 문서, 자원 문서 패키지 .., 거절의 부정 조건, 전이는 400 또는 409)을 어기면 문구
package tangdown

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// aliasGateProblem returns why the do statement e, whose condition is a
// case of another TANGDOWN package (`별칭`.`사안`, e.NodeAlias set), breaks
// the gate pattern (GRAMMAR.md), or "": only a flow document uses a
// resource case, through an alias of the resource documents' package
// "..", as the negated condition (이 아니면) of a rejection, and a
// transition refuses with 400 or 409 (gateCode). A do without an alias
// condition gives "".
func (d *Document) aliasGateProblem(e ast.Exec) string {
	if e.NodeAlias == "" {
		return ""
	}
	p, _ := d.seePath(e.NodeAlias)
	code := gateCode(caseKindOf(e.Node))
	shown := code
	if shown == "" {
		shown = "<status>"
	}
	switch {
	case d.Kind != KindFlow:
		return "only a flow document uses another document's case"
	case pathClass(p) != classDoc:
		return fmt.Sprintf("alias %q is not the resource documents' package (..)", e.NodeAlias)
	case !e.Unless || !d.isReject(e):
		return fmt.Sprintf("a resource case is used only as a gate: write `%s`.`%s` 이 아니면 {code: %s, message: \"…\"} 로 `error`.`Response` 한다", e.NodeAlias, e.Node, shown)
	case !validGateStatus(code, rejectStatus(e)):
		return fmt.Sprintf("refuses with code %q, want %s or 400", rejectStatus(e), code)
	default:
		return ""
	}
}
