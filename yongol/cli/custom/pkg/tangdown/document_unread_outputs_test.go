//ff:func feature=tangdown type=test control=sequence
//ff:what Document.unreadOutputs — 읽힌 키 집합에 없는 출력마다 보고, response와 읽힌 키는 통과
package tangdown

import "testing"

func TestDocumentUnreadOutputs(t *testing.T) {
	d := mustDoc(t, "services/a/Op.md", KindFlow, flowDoc("Op", "## tangdown:업무\n- `Op` 를 한다면\n"+
		"  1. {v: 1} 로 `외부`.`Run` 해서 {result: 맥락[\"a\"], extra: 맥락[\"b\"][\"c\"]} 에 쓴다\n"+ // 17: b unread
		"  2. {v: 1} 로 `외부`.`Make` 해서 {result: 맥락[\"response\"]} 에 쓴다\n"))
	got := d.unreadOutputs(map[string]bool{"a": true})
	expectLines(t, got, 17)
	ruleMessage(t, got, `output extra of 외부.Run writes 맥락["b"]`)
}
