//go:build ignore

// 지울 파일: YGV-024 은퇴(403 거절을 권한 관문으로 묶지 않는다, 2026-12-05 사용자 승인 B9). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=test control=sequence
//ff:what tg26ForbiddenGate — 권한 관문 아닌 사안의 부정 조건인 403 거절 줄을 찾고 권한 관문·다른 상태 거절·거절 아닌 do는 넘긴다
package tangdown

import "testing"

func TestTg26ForbiddenGate(t *testing.T) {
	src := flowDoc("Run", "## tangdown:규칙\n"+ // 15
		"- `current-claim` 이 비어 있지 않으면 `진행` 이다\n\n"+ // 16
		"## tangdown:사안\n"+ // 18
		"- `권한 확인` 의 경우에\n"+ // 19
		"  1. `실행` 은 `자원`.`실행 권한` 판정 쓰는 일반 규칙이다\n"+ // 20
		"- `전제 확인` 의 경우에\n"+ // 21
		"  1. `진행` 은 일반 규칙이다\n\n"+ // 22
		"## tangdown:업무\n"+ // 24
		"- `Run` 을 한다면\n"+ // 25
		"  1. `권한 확인` 이 아니면 {code: 403, message: \"Forbidden\"} 로 `error`.`Response` 한다\n"+ // 26
		"  2. `전제 확인` 이 아니면 {code: 403, message: \"no\"} 로 `error`.`Response` 한다\n"+ // 27
		"  3. `전제 확인` 이 아니면 {code: 404, message: \"no\"} 로 `error`.`Response` 한다\n"+ // 28
		"  4. `전제 확인` 이면 `외부`.`Log` 한다\n") // 29
	got := tg26ForbiddenGate(mustDoc(t, "services/x/Run.md", KindFlow, src))
	expectLines(t, got, 27)
	ruleMessage(t, got, `403 rejection: case "전제 확인" is not a permission gate`)
	ruleClean(t, tg26ForbiddenGate)
}
