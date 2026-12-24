//ff:func feature=tangdown type=test control=sequence
//ff:what tg33ReservedName — 예약 맥락 루트 이름의 정의를 찾고, `응답` 같은 다른 이름은 어느 문서에서나 넘긴다
package tangdown

import "testing"

func TestTg33ReservedName(t *testing.T) {
	src := flowDoc("Run", "## tangdown:정의\n"+ // 15
		"- `current-claim` 은 10 을 뜻한다\n"+ // 16
		"- `client` 는 [\"a\"] 을 뜻한다\n"+ // 17
		"- `응답` 은 \"id\" 을 뜻한다\n"+ // 18
		"- `한도` 는 10 을 뜻한다\n\n"+ // 19
		minCase+"\n"+ // 21-26
		"## tangdown:업무\n"+ // 28
		"- `Run` 을 한다면\n"+ // 29
		"  1. `단계` 이면 `외부`.`Log` 한다\n") // 30
	got := tg33ReservedName(mustDoc(t, "services/x/Run.md", KindFlow, src))
	expectLines(t, got, 16, 17)
	ruleMessage(t, got, `definition name "current-claim" is a reserved context root`, `"client"`)

	// 응답 is an ordinary definition name, in a resource document too.
	res := mustDoc(t, "services/jobs.md", KindResource, ruleResourceDoc("jobs", "## tangdown:정의\n- `응답` 은 [\"a\"] 을 뜻한다\n\n"+minCase))
	expectLines(t, tg33ReservedName(res))
	ruleClean(t, tg33ReservedName)
}
