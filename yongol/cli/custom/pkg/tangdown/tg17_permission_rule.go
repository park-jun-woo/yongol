//go:build ignore

// 지울 파일: 권한 사안 이름 꼴("… 권한") 구분을 없앴다(2026-12-05 사용자 결정, YGV-017 은퇴). 권한 판정은 tangstd policy 규칙으로 쓰고 이름 끝 글자에 뜻을 두지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGV-017 — 권한 사안에 일반 규칙이 없다(언제나 거부)
package tangdown

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// tg17PermissionRule finds permission cases with no general node: such a
// case never holds, so every caller would be denied.
func tg17PermissionRule(d *Document) []finding {
	if d.Kind != KindResource {
		return nil
	}
	var out []finding
	for _, c := range d.AST.Cases {
		if isPermissionName(c.Name) && !hasRole(c, ast.GeneralRule) {
			out = append(out, finding{Line: c.Line, Message: fmt.Sprintf("permission case %q has no general rule, so it never allows", c.Name), Advice: "Add the rule that grants the permission as a general rule"})
		}
	}
	return out
}
