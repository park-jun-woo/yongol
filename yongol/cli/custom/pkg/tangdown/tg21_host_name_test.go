//ff:func feature=tangdown type=test control=sequence
//ff:what tg21HostName — Go 공개 식별자 꼴이 아닌 host 함수 이름 줄을 찾는다
package tangdown

import "testing"

func TestTg21HostName(t *testing.T) {
	src := flowDoc("Run", "## tangdown:규칙\n"+
		"- `진행` 은 `외부`.`Always` 쓰는 규칙이다\n"+ // 16
		"- `준비됨` 은 `외부`.`isReady` 쓰는 규칙이다\n\n"+ // 17
		"## tangdown:사안\n"+ // 19
		"- `단계` 의 경우에\n"+ // 20
		"  1. `진행` 은 일반 규칙이다\n\n"+ // 21
		"## tangdown:업무\n"+ // 23
		"- `Run` 을 한다면\n"+ // 24
		"  1. `단계` 이면 `외부`.`send_mail` 한다\n") // 25
	got := tg21HostName(mustDoc(t, "services/x/Run.md", KindFlow, src))
	expectLines(t, got, 17, 25)
	ruleMessage(t, got, `host function "isReady" is not an exported Go identifier`, `"send_mail"`)
	ruleClean(t, tg21HostName)
}
