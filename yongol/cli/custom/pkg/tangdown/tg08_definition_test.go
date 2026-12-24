//ff:func feature=tangdown type=test control=sequence
//ff:what tg08Definition — 구조체·파일·타입 붙은 상수 정의를 찾고 평범한 상수·목록은 넘긴다
package tangdown

import "testing"

func TestTg08Definition(t *testing.T) {
	src := flowDoc("Run", "## tangdown:정의\n"+
		"- `한도` 는 10 을 뜻한다\n"+ // 16
		"- `신청인` 은 다음을 뜻한다\n"+ // 17
		"  1. `연소득` 을 가진다, 타입 Currency\n"+ // 18
		"- `차단 목록` 은 `JSON 목록` 을 \"./x.json\" 파일에서 읽는다\n"+ // 19
		"- `신용 기준` 은 650 을 뜻한다, 타입 `외부`.`Threshold`\n"+ // 20
		"- `역할들` 은 [\"admin\", \"owner\"] 을 뜻한다\n\n"+ // 21
		ruleMinCase)
	got := tg08Definition(mustDoc(t, "services/x/Run.md", KindFlow, src))
	expectLines(t, got, 17, 19, 20)
	ruleMessage(t, got, `struct definition "신청인"`, `file-backed definition "차단 목록"`, `typed constant "신용 기준"`)
	ruleClean(t, tg08Definition)
}
