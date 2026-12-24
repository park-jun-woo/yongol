//go:build ignore

// 지울 파일: 새 TANGDOWN 구조(사안은 판정만, do 인자·출력은 do 문장, 거절은 error.Response)에서 쓰지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=test control=sequence
//ff:what tg12ResourceExec — 자원 문서 사안의 실행·되돌림·진행 간선 줄을 찾고 흐름 문서는 넘긴다
package tangdown

import "testing"

func TestTg12ResourceExec(t *testing.T) {
	body := "## tangdown:참조\n" + // 6
		"- `외부` 는 `pkg/ext` 에서 참조한다\n\n" + // 7
		"## tangdown:규칙\n" + // 9
		"- `me` 의 `role` 이 \"admin\" 와 같으면 `관리자` 이다\n\n" + // 10
		"## tangdown:사안\n" + // 12
		"- `생성 권한` 의 경우에\n" + // 13
		"  - `관리자` 는 일반 규칙이다\n" + // 14
		"  - `관리자` 이면 `외부`.`Log` 한다\n" + // 15
		"  - `관리자` 이면 `외부`.`Undo` 로 되돌린다\n" + // 16
		"  - `관리자` 이면 `수정 권한` 진행한다\n" + // 17
		"- `수정 권한` 의 경우에\n" + // 18
		"  - `관리자` 는 일반 규칙이다\n" // 19
	got := tg12ResourceExec(mustDoc(t, "services/jobs.md", KindResource, ruleResourceDoc("jobs", body)))
	expectLines(t, got, 15, 16, 17)
	ruleMessage(t, got, "no execution edges", "no execution edges", "no execution edges")

	expectLines(t, tg12ResourceExec(mustDoc(t, "services/x/Run.md", KindFlow, flowDoc("Run", ruleMinCase))))
	ruleClean(t, tg12ResourceExec)
}
