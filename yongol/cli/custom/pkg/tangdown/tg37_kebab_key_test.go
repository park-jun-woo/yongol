//ff:func feature=tangdown type=test control=sequence
//ff:what tg37KebabKey — do 문장의 인자 이름·맥락 키·출력 키·출력 이름과 규칙 인자 경로의 둘째 단계가 kebab-case가 아니면 찾고, 규칙 밖 경로 단계는 do 쪽에서만 본다
package tangdown

import "testing"

func TestTg37KebabKey(t *testing.T) {
	src := flowDoc("Run", "## tangdown:규칙\n"+ // 15
		"- `진행` 은 {value: 맥락[\"current-claim\"][\"org_id\"], target: \"x\"} 을 기준으로 하는 `외부`.`Equals` 쓰는 규칙이다\n"+ // 16
		"- `관리` 는 {value: 맥락[\"current-claim\"][\"role\"], target: \"admin\"} 을 기준으로 하는 `외부`.`Equals` 쓰는 규칙이다\n\n"+ // 17
		"## tangdown:사안\n"+ // 19
		"- `단계` 의 경우에\n"+ // 20
		"  1. `진행` 은 일반 규칙이다\n\n"+ // 21
		"## tangdown:업무\n"+ // 23
		"- `Run` 을 한다면\n"+ // 24
		"  1. `단계` 이면 {orgId: 맥락[\"request\"][\"Org\"], name: \"Lit\"} 로 `외부`.`Send` 해서 {Result: 맥락[\"out\"][\"Sub\"]} 에 쓴다\n"+ // 25
		"  2. {id: 맥락[\"request\"][\"Bad_Step\"]} 로 `외부`.`Log` 한다\n") // 26
	got := tg37KebabKey(mustDoc(t, "services/x/Run.md", KindFlow, src))
	expectLines(t, got, 25, 25, 25, 25, 26, 16)
	ruleMessage(t, got, `"orgId" in the do statement of 외부.Send`, `"Org"`, `"Sub"`, `"Result"`, `"Bad_Step" in the do statement of 외부.Log`, `path step "org_id" (in rule "진행")`)
	ruleClean(t, tg37KebabKey)
}
