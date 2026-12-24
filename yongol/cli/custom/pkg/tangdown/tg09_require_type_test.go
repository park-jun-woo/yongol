//ff:func feature=tangdown type=test control=sequence
//ff:what tg09RequireType — 사안·업무의 `필수다, 타입 T` 줄을 찾고 타입 없는 `필수다` 는 넘긴다
package tangdown

import "testing"

func TestTg09RequireType(t *testing.T) {
	src := flowDoc("Run", "## tangdown:규칙\n"+
		"- `진행` 은 `외부`.`Always` 쓰는 규칙이다\n\n"+ // 16
		"## tangdown:사안\n"+ // 18
		"- `단계` 의 경우에\n"+ // 19
		"  1. `request` 는 필수다\n"+ // 20
		"  2. `current-claim` 는 필수다, 타입 Text\n"+ // 21
		"  3. `진행` 은 일반 규칙이다\n\n"+ // 22
		"## tangdown:업무\n"+ // 24
		"- `Run` 을 한다면\n"+ // 25
		"  1. `request` 는 필수다, 타입 Text\n"+ // 26
		"  2. `단계` 이면 `외부`.`Run` 한다\n") // 27
	got := tg09RequireType(mustDoc(t, "services/x/Run.md", KindFlow, src))
	expectLines(t, got, 21, 26)
	ruleMessage(t, got, `required field "current-claim" has a type`, `required field "request" has a type`)
	ruleClean(t, tg09RequireType)
}
