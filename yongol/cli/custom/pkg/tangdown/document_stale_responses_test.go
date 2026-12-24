//ff:func feature=tangdown type=test control=sequence
//ff:what Document.staleResponses — 바뀐 행 키를 읽는 응답은 바뀔 때마다 한 번만, 앞서 쓰지 않은 키의 변경은 보지 않는다
package tangdown

import "testing"

func TestDocumentStaleResponses(t *testing.T) {
	d := mustDoc(t, "services/a/Op.md", KindFlow, responseFlow("",
		"  1. {id: 맥락[\"request\"][\"id\"]} 로 `모델`.`PostFindByID` 해서 {result: 맥락[\"posts\"]} 에 쓴다\n"+
			"  2. {id: 맥락[\"posts\"][\"id\"]} 로 `모델`.`PostDelete` 한다\n"+
			"  3. {post: 맥락[\"posts\"]} 로 `response`.`JSON` 한다\n"+ // 17
			"  4. {post: 맥락[\"posts\"]} 로 `response`.`JSON` 한다\n"+ // reported once
			"  5. {id: 맥락[\"users\"][\"id\"]} 로 `모델`.`UserDelete` 한다\n"+ // users never written
			"  6. {user: 맥락[\"users\"]} 로 `response`.`JSON` 한다\n"))
	expectLines(t, d.staleResponses(d.AST.Provides[0].Execs), 17)
}
