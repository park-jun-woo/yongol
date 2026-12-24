//ff:func feature=tangdown type=test control=sequence
//ff:what tg05Certainty — 확신 게이트(`확신 N% 이상이면`)가 붙은 업무 do 문장 줄만 찾는다
package tangdown

import "testing"

func TestTg05Certainty(t *testing.T) {
	src := flowDoc("Run", minCase+"\n"+ // 15-20
		"## tangdown:업무\n"+ // 22
		"- `Run` 을 한다면\n"+ // 23
		"  1. `단계` 확신 75% 이상이면 한 번만 `외부`.`Send` 한다\n"+ // 24
		"  2. `단계` 이면 `외부`.`Log` 한다\n") // 25
	got := tg05Certainty(mustDoc(t, "services/x/Run.md", KindFlow, src))
	expectLines(t, got, 24)
	ruleMessage(t, got, "certainty gate (확신)")
	ruleClean(t, tg05Certainty)
}
