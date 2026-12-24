//ff:func feature=tangdown type=test control=sequence
//ff:what tg15TransitionForm — 전이 사안의 일반 규칙이 행 키(rowKey)의 from 상태를 보는 호스트 규칙이 아니면 그 줄을 찾고 흐름 문서는 넘긴다
package tangdown

import "testing"

func TestTg15TransitionForm(t *testing.T) {
	body := "## tangdown:참조\n" + // 6
		"- `정책` 은 `tangstd/policy` 에서 참조한다\n" + // 7
		"- `상태` 는 `tangstd/state` 에서 참조한다\n\n" + // 8
		"## tangdown:규칙\n" + // 10
		"- `관리자` 는 {user: 맥락[\"current-claim\"], user-role: 맥락[\"current-claim\"][\"role\"], role: \"admin\"} 을 기준으로 하는 `정책`.`IsInRole` 쓰는 규칙이다\n" + // 11
		"- `초안` 은 {from: \"draft\", current-state: 맥락[\"execution-logs\"][\"status\"]} 을 기준으로 하는 `상태`.`IsCurrentState` 쓰는 규칙이다\n" + // 12
		"- `옛 초안` 은 {from: \"draft\", current-state: 맥락[\"execution_logs\"][\"status\"]} 을 기준으로 하는 `상태`.`IsCurrentState` 쓰는 규칙이다\n\n" + // 13
		"## tangdown:사안\n" + // 15
		"- `생성 권한` 의 경우에\n" + // 16
		"  1. `관리자` 는 일반 규칙이다\n" + // 17
		"- `draft → active` 의 경우에\n" + // 18
		"  1. `초안` 은 일반 규칙이다\n" + // 19
		"- `draft → done` 의 경우에\n" + // 20
		"  1. `관리자` 는 일반 규칙이다\n" + // 21
		"- `draft → gone` 의 경우에\n" + // 22
		"  1. `옛 초안` 은 일반 규칙이다\n" // 23
	got := tg15TransitionForm(mustDoc(t, "services/execution_logs.md", KindResource, ruleResourceDoc("execution_logs", body)))
	expectLines(t, got, 20, 22)
	ruleMessage(t, got, `transition case "draft → done" must have exactly one general rule that tests the from-state: {from: "draft", current-state: 맥락["execution-logs"]["<열>"]}`, `"draft → gone"`)

	expectLines(t, tg15TransitionForm(mustDoc(t, "services/x/Run.md", KindFlow, flowDoc("Run", minCase))))
	ruleClean(t, tg15TransitionForm)
}
