//ff:func feature=tangdown type=test control=sequence
//ff:what YGV-041 — 400~599 밖이거나 등록되지 않은 거절 code마다 진단, 등록된 4xx·5xx와 맥락 값·정수 아닌 값·거절 아닌 do는 통과
package tangdown

import "testing"

func TestTg41RejectStatus(t *testing.T) {
	d := mustDoc(t, "services/a/Op.md", KindFlow, flowDoc("Op", "## tangdown:업무\n- `Op` 를 한다면\n"+
		"  1. {code: 200, message: \"Not found\"} 로 `error`.`Response` 한다\n"+ // 17
		"  2. {code: 600, message: \"x\"} 로 `error`.`Response` 한다\n"+ // 18
		"  3. {code: 499, message: \"x\"} 로 `error`.`Response` 한다\n"+ // 19
		"  4. {code: 404, message: \"x\"} 로 `error`.`Response` 한다\n"+ // good
		"  5. {code: 503, message: \"x\"} 로 `error`.`Response` 한다\n"+ // good
		"  6. {code: 맥락[\"request\"][\"code\"], message: \"x\"} 로 `error`.`Response` 한다\n"+ // run-time value
		"  7. {code: \"200\", message: \"x\"} 로 `error`.`Response` 한다\n"+ // YGV-040's
		"  8. {code: 200} 로 `외부`.`Response` 한다\n")) // not a rejection
	got := tg41RejectStatus(d)
	expectLines(t, got, 17, 18, 19)
	ruleMessage(t, got, "code 200 is not a 4xx or 5xx status", "code 600 is not a 4xx", "code 499 is not a registered")
	ruleClean(t, tg41RejectStatus)
}
