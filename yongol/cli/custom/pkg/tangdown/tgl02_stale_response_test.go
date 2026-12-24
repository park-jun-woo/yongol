//ff:func feature=tangdown type=test control=sequence
//ff:what YGL-002 — id로 바꾼 뒤 다시 쓰지 않은 행 키를 응답이 읽으면 lint, 결과를 다시 쓰거나 다른 키를 응답하면 통과
package tangdown

import "testing"

func TestTgl02StaleResponse(t *testing.T) {
	bad := mustDoc(t, "services/a/Op.md", KindFlow, responseFlow("",
		"  1. {id: 맥락[\"request\"][\"id\"]} 로 `모델`.`PostFindByID` 해서 {result: 맥락[\"posts\"]} 에 쓴다\n"+
			"  2. {id: 맥락[\"posts\"][\"id\"], title: 맥락[\"request\"][\"title\"]} 로 `모델`.`PostUpdate` 한다\n"+
			"  3. {post: {id: 맥락[\"posts\"][\"id\"]}} 로 `response`.`JSON` 한다\n")) // 17
	got := tgl02StaleResponse(bad)
	expectLines(t, got, 17)
	ruleMessage(t, got, `response reads 맥락["posts"], which 모델.PostUpdate (line 16) changed`)
	good := mustDoc(t, "services/a/Op.md", KindFlow, responseFlow("",
		"  1. {id: 맥락[\"request\"][\"id\"]} 로 `모델`.`PostFindByID` 해서 {result: 맥락[\"posts\"]} 에 쓴다\n"+
			"  2. {id: 맥락[\"posts\"][\"id\"], title: 맥락[\"request\"][\"title\"]} 로 `모델`.`PostUpdate` 해서 {result: 맥락[\"posts\"]} 에 쓴다\n"+
			"  3. {id: 맥락[\"posts\"][\"id\"]} 로 `모델`.`PostDelete` 한다\n"+
			"  4. {id: 맥락[\"posts\"][\"id\"]} 로 `외부`.`Reload` 해서 {result: 맥락[\"posts\"]} 에 쓴다\n"+
			"  5. {post: 맥락[\"posts\"]} 로 `response`.`JSON` 한다\n"))
	expectLines(t, tgl02StaleResponse(good))
	ruleClean(t, tgl02StaleResponse)
}
