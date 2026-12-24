//go:build ignore

// 지울 파일: 권한 사안 이름 꼴("… 권한") 구분을 없앴다(2026-12-05 사용자 결정, YGV-017 은퇴). 권한 판정은 tangstd policy 규칙으로 쓰고 이름 끝 글자에 뜻을 두지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=test control=sequence
//ff:what tg17PermissionRule — 일반 규칙 없는 권한 사안 줄을 찾고 전이 사안·흐름 문서는 넘긴다
package tangdown

import "testing"

func TestTg17PermissionRule(t *testing.T) {
	body := "## tangdown:규칙\n" + // 6
		"- `current-claim` 의 `role` 이 \"admin\" 와 같으면 `관리자` 이다\n" + // 7
		"- `current-claim` 의 `role` 이 \"guest\" 와 같으면 `손님` 이다\n\n" + // 8
		"## tangdown:사안\n" + // 10
		"- `생성 권한` 의 경우에\n" + // 11
		"  1. `손님` 은 반박 규칙이다\n" + // 12
		"- `수정 권한` 의 경우에\n" + // 13
		"  1. `관리자` 는 일반 규칙이다\n" + // 14
		"- `draft → active` 의 경우에\n" + // 15
		"  1. `손님` 은 반박 규칙이다\n" // 16
	got := tg17PermissionRule(mustDoc(t, "services/jobs.md", KindResource, ruleResourceDoc("jobs", body)))
	expectLines(t, got, 11)
	ruleMessage(t, got, `permission case "생성 권한" has no general rule`)

	expectLines(t, tg17PermissionRule(mustDoc(t, "services/x/Run.md", KindFlow, flowDoc("Run", ruleMinCase))))
	ruleClean(t, tg17PermissionRule)
}
