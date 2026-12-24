//ff:func feature=tangdown type=test control=sequence
//ff:what tg10Internal — `발생 시`·`매 …마다` 내부 줄을 모두 찾고 내부 줄이 없으면 넘긴다
package tangdown

import "testing"

func TestTg10Internal(t *testing.T) {
	src := flowDoc("Run", ruleMinCase+"\n"+ // 15-20
		"## tangdown:내부\n"+ // 22
		"- 매 30초마다\n"+ // 23
		"  1. `단계` 이면 한 번만 `외부`.`Run` 한다\n"+ // 24
		"- 매 1초마다, `단계` 까지\n"+ // 25
		"  1. `단계` 이면 한 번만 `외부`.`Run` 한다\n"+ // 26
		"- `job.done` 발생 시\n"+ // 27
		"  1. `단계` 이면 한 번만 `외부`.`Run` 한다\n") // 28
	got := tg10Internal(mustDoc(t, "services/x/Run.md", KindFlow, src))
	expectLines(t, got, 23, 25, 27)
	ruleMessage(t, got, "not used in the yongol profile", "not used in the yongol profile", "not used in the yongol profile")
	ruleClean(t, tg10Internal)
}
