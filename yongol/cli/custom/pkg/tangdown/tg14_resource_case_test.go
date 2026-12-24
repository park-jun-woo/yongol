//go:build ignore

// 지울 파일: YGV-014 은퇴(공유 사안 문서가 일반 공유 판정도 받는다, 2026-12-05 사용자 승인 B2). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=test control=sequence
//ff:what tg14ResourceCase — 자원 사안 이름이 "… 권한"·"A → B" 꼴이 아니면 그 줄을 찾고 흐름 문서는 넘긴다
package tangdown

import "testing"

func TestTg14ResourceCase(t *testing.T) {
	body := "## tangdown:규칙\n" + // 6
		"- `current-claim` 의 `role` 이 \"admin\" 와 같으면 `관리자` 이다\n" + // 7
		"- `jobs` 의 `status` 가 \"draft\" 와 같으면 `초안` 이다\n\n" + // 8
		"## tangdown:사안\n" + // 10
		"- `생성 권한` 의 경우에\n" + // 11
		"  1. `관리자` 는 일반 규칙이다\n" + // 12
		"- `draft → active` 의 경우에\n" + // 13
		"  1. `초안` 은 일반 규칙이다\n" + // 14
		"- `관리자 전제` 의 경우에\n" + // 15
		"  1. `관리자` 는 일반 규칙이다\n" // 16
	got := tg14ResourceCase(mustDoc(t, "services/jobs.md", KindResource, ruleResourceDoc("jobs", body)))
	expectLines(t, got, 15)
	ruleMessage(t, got, `resource case "관리자 전제" is neither a permission`)

	expectLines(t, tg14ResourceCase(mustDoc(t, "services/x/Run.md", KindFlow, flowDoc("Run", ruleMinCase))))
	ruleClean(t, tg14ResourceCase)
}
