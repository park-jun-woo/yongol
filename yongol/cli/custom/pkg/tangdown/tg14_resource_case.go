//go:build ignore

// 지울 파일: YGV-014 은퇴(공유 사안 문서가 일반 공유 판정도 받는다, 2026-12-05 사용자 승인 B2). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGV-014 — 자원 문서 사안 이름이 권한("… 권한")도 전이("A → B")도 아니다
package tangdown

import "fmt"

// tg14ResourceCase finds resource cases whose name has neither the
// permission nor the transition form (GRAMMAR.md).
func tg14ResourceCase(d *Document) []finding {
	if d.Kind != KindResource {
		return nil
	}
	var out []finding
	for _, c := range d.AST.Cases {
		if caseKindOf(c.Name) == "" {
			out = append(out, finding{Line: c.Line, Message: fmt.Sprintf("resource case %q is neither a permission (\"… 권한\") nor a transition (\"A → B\")", c.Name), Advice: "Rename it, or move a premise to the flow document"})
		}
	}
	return out
}
