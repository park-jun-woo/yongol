//ff:func feature=tangdown type=test control=sequence
//ff:what tg23HostKind — 모델 함수 종류 위반과 한 함수를 두 종류로 쓴 줄을 찾고 같은 종류 반복·별칭 없는 참조·Funcs 패키지 이름(YGV-034 몫)은 넘긴다
package tangdown

import "testing"

func TestTg23HostKind(t *testing.T) {
	src := flowDoc("Run", "## tangdown:규칙\n"+ // 15
		"- `진행` 은 `외부`.`Check` 쓰는 규칙이다\n"+ // 16
		"- `또 진행` 은 `외부`.`Check` 쓰는 규칙이다\n"+ // 17
		"- `모델 규칙` 은 `모델`.`JobFind` 쓰는 규칙이다\n"+ // 18
		"- `점수 높음` 은 {value: 맥락[\"request\"][\"score\"], target: 10} 을 기준으로 하는 `외부`.`IsGreaterThan` 쓰는 규칙이다\n"+ // 19
		"- `미상` 은 `없는`.`Foo` 쓰는 규칙이다\n"+ // 20
		"- `또 미상` 은 `없는`.`Foo` 쓰는 규칙이다\n\n"+ // 21
		"## tangdown:사안\n"+ // 23
		"- `단계` 의 경우에\n"+ // 24
		"  1. `진행` 은 일반 규칙이다\n\n"+ // 25
		"## tangdown:업무\n"+ // 27
		"- `Run` 을 한다면\n"+ // 28
		"  1. `단계` 이면 `외부`.`Check` 한다\n"+ // 29
		"  2. `단계` 이면 `큐`.`Nope` 한다\n"+ // 30
		"  3. `단계` 이면 `큐`.`Publish` 한다\n") // 31
	got := tg23HostKind(mustDoc(t, "services/x/Run.md", KindFlow, src))
	expectLines(t, got, 18, 29)
	ruleMessage(t, got, `model function "JobFind" is used as rule`, "host function 외부.Check is used as rule and as do")
	ruleClean(t, tg23HostKind)
}
