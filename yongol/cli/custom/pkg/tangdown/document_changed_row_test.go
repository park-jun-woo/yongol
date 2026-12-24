//ff:func feature=tangdown type=test control=sequence
//ff:what Document.changedRow — 출력 없는 모델 do가 앞서 쓴 키의 id로 바꾸면 그 키, 출력·모델 아님·id 아닌 열·안 쓴 키는 ""
package tangdown

import "testing"

func TestDocumentChangedRow(t *testing.T) {
	d := mustDoc(t, "services/a/Op.md", KindFlow, responseFlow("",
		"  1. {id: 맥락[\"posts\"][\"id\"]} 로 `모델`.`PostUpdate` 한다\n"+
			"  2. {id: 맥락[\"posts\"][\"id\"]} 로 `모델`.`PostUpdate` 해서 {result: 맥락[\"posts\"]} 에 쓴다\n"+
			"  3. {id: 맥락[\"posts\"][\"id\"]} 로 `외부`.`Touch` 한다\n"+
			"  4. {id: 맥락[\"posts\"][\"org-id\"]} 로 `모델`.`OrgUpdate` 한다\n"+
			"  5. {id: 맥락[\"users\"][\"id\"]} 로 `모델`.`UserUpdate` 한다\n"))
	written := map[string]bool{"posts": true}
	want := []string{"posts", "", "", "", ""}
	for i, e := range d.AST.Provides[0].Execs {
		if got := d.changedRow(e, written); got != want[i] {
			t.Errorf("do %d: %q, want %q", i+1, got, want[i])
		}
	}
}
