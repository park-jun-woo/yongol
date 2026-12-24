//ff:func feature=tangdown type=test control=sequence
//ff:what YGV-040 — code·message가 빠지거나 종류가 틀린 거절마다 진단, 정수·문자열·맥락 값과 거절이 아닌 do는 통과
package tangdown

import "testing"

func TestTg40RejectArgs(t *testing.T) {
	d := mustDoc(t, "services/a/Op.md", KindFlow, flowDoc("Op", "## tangdown:업무\n- `Op` 를 한다면\n"+
		"  1. {code: 404} 로 `error`.`Response` 한다\n"+ // 17
		"  2. {message: \"Not found\"} 로 `error`.`Response` 한다\n"+ // 18
		"  3. {code: \"404\", message: 404} 로 `error`.`Response` 한다\n"+ // 19
		"  4. {code: 404.5, message: {text: \"x\"}} 로 `error`.`Response` 한다\n"+ // 20
		"  5. {code: 404, message: \"Not found\"} 로 `error`.`Response` 한다\n"+ // good
		"  6. {code: 맥락[\"request\"][\"code\"], message: 맥락[\"request\"][\"text\"]} 로 `error`.`Response` 한다\n"+ // good: run-time values
		"  7. {code: \"x\"} 로 `외부`.`Response` 한다\n")) // not a rejection
	got := tg40RejectArgs(d)
	expectLines(t, got, 17, 18, 19, 19, 20, 20)
	ruleMessage(t, got, "no message", "no code", `code "404" is not an integer`, "message 404 is not a string", "code 404.5 is not an integer", "message (object) is not a string")
	ruleClean(t, tg40RejectArgs)
}
