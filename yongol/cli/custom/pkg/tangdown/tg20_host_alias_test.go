//ff:func feature=tangdown type=test control=sequence
//ff:what tg20HostAlias — 별칭 없는 host 참조와 규칙 선언 없는 사안 노드 줄을 찾는다
package tangdown

import "testing"

func TestTg20HostAlias(t *testing.T) {
	src := flowDoc("Run", "## tangdown:규칙\n"+
		"- `진행` 은 `외부`.`Always` 쓰는 규칙이다\n"+ // 16
		"- `직접` 은 `IsReady` 쓰는 규칙이다\n\n"+ // 17
		"## tangdown:사안\n"+ // 19
		"- `단계` 의 경우에\n"+ // 20
		"  1. `진행` 은 일반 규칙이다\n"+ // 21
		"  2. `직접` 은 일반 규칙이다\n"+ // 22
		"  3. `숨은 함수` 는 반박 규칙이다\n"+ // 23
		"  4. `숨은 함수` 이면 `진행` 무효다\n") // 24
	got := tg20HostAlias(mustDoc(t, "services/x/Run.md", KindFlow, src))
	expectLines(t, got, 17, 23)
	ruleMessage(t, got, `host function "IsReady" has no package alias`, `node "숨은 함수" is not declared in tangdown:규칙`)
	ruleClean(t, tg20HostAlias)
}
