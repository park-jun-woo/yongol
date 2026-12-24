//go:build ignore

// 지울 파일: YGV-024 은퇴(403 거절을 권한 관문으로 묶지 않는다, 2026-12-05 사용자 승인 B9). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGV-024 — 403 거절이 권한 관문 사안의 부정 조건이 아니다(권한/전제 구분)
package tangdown

import "fmt"

// tg26ForbiddenGate finds 403 rejections that are not permission gates
// (see forbiddenProblem): a premise refuses with another status, a
// permission only through a gate case checking resource permission cases.
func tg26ForbiddenGate(d *Document) []finding {
	var out []finding
	for _, e := range d.execs() {
		if !d.isReject(e) || rejectStatus(e) != gateForbidden {
			continue
		}
		if p := d.forbiddenProblem(e); p != "" {
			out = append(out, finding{Line: e.Line, Message: "403 rejection: " + p, Advice: fmt.Sprintf("Refuse with %s only unless a gate case checking `자원`.`… 권한` holds; reject a premise with another status", gateForbidden)})
		}
	}
	return out
}
