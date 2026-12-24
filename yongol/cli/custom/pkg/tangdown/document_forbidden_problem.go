//go:build ignore

// 지울 파일: YGV-024 은퇴(403 거절을 권한 관문으로 묶지 않는다, 2026-12-05 사용자 승인 B9). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=rule control=selection
//ff:what Document.forbiddenProblem — 403 거절 do가 권한 관문 사안의 부정 조건이 아니면 문구(권한/전제 구분)
package tangdown

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// forbiddenProblem returns why the 403 rejection e is not a permission
// gate, or "": it must fire unless a case holds whose general rules are
// all checks of resource permission cases. A premise (not found, no
// credit) refuses with another status. An undeclared condition case is
// tangdown's own error.
func (d *Document) forbiddenProblem(e ast.Exec) string {
	if e.Node == "" || !e.Unless {
		return "it is not the negated condition of a case (`<관문 사안>` 이 아니면 …), so it refuses unconditionally or when something holds"
	}
	c, ok := d.caseNamed(e.Node)
	if !ok {
		return ""
	}
	if kind, gate := d.gateKind(*c); gate && kind == CasePermission {
		return ""
	}
	return fmt.Sprintf("case %q is not a permission gate (its general rules are not all checks of `자원`.`… 권한`)", e.Node)
}
