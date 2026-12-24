//ff:func feature=oatg type=test control=sequence
//ff:what itemUses — 리터럴 안(깊이 무관) request·query 읽기를 do 인자 읽기로, 루트 통째는 빈 이름
package oatg

import "testing"

func TestItemUses(t *testing.T) {
	b := testBound(t, "CreatePost",
		"{a: {b: [맥락[\"request\"][\"title\"]], c: 맥락[\"query\"]}, d: 맥락[\"request\"][\"x\"]} 로 `모델`.`PostCreate` 한다")[0]
	got := itemUses(b, b.Exec.Args[0].Items)
	if len(got) != 2 || got[0].Name != "title" || got[1].Name != "" || got[0].Site != siteArgument || got[0].Dir != "services/post" || got[0].Op != b.Op {
		t.Fatalf("%+v", got)
	}
}
