//ff:func feature=tangdown type=test control=sequence
//ff:what tg07Level — `실패를/검토를 보고하는` 노드 줄만 찾는다
package tangdown

import "testing"

func TestTg07Level(t *testing.T) {
	src := flowDoc("Run", "## tangdown:규칙\n"+
		"- `진행` 은 `외부`.`Always` 쓰는 규칙이다\n"+ // 16
		"- `막힘` 은 `외부`.`Always` 쓰는 규칙이다\n"+ // 17
		"- `의심` 은 `외부`.`Always` 쓰는 규칙이다\n\n"+ // 18
		"## tangdown:사안\n"+ // 20
		"- `단계` 의 경우에\n"+ // 21
		"  1. `진행` 은 일반 규칙이다\n"+ // 22
		"  2. `막힘` 은 실패를 보고하는 반박 규칙이다\n"+ // 23
		"  3. `의심` 은 검토를 보고하는 반박 규칙이다\n"+ // 24
		"  4. `막힘` 이면 `진행` 무효다\n") // 25
	got := tg07Level(mustDoc(t, "services/x/Run.md", KindFlow, src))
	expectLines(t, got, 23, 24)
	ruleMessage(t, got, "report level (보고하는)", "report level (보고하는)")
	ruleClean(t, tg07Level)
}
