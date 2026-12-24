//ff:func feature=oatg type=test control=iteration dimension=1
//ff:what uses — 최상위 do 인자·리터럴 안 읽기를 op에 묶고, 루트 통째는 빈 이름, request·query 아닌 루트는 뺀다
package oatg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

func TestUses(t *testing.T) {
	doc := parseDoc(t, "services/post/CreatePost.md", testDoc("CreatePost",
		"{a: 맥락[\"request\"][\"title\"], b: {c: 맥락[\"query\"][\"tag\"]}, d: 맥락[\"client\"][\"ip\"], e: 맥락[\"request\"]} 로 `모델`.`PostCreate` 한다"))
	ops := testOps(t)
	got := uses(&tangdown.Set{Docs: []*tangdown.Document{doc}}, opIndex(ops))
	names := map[string]bool{}
	for _, u := range got {
		if u.Op == nil || u.Op.Op.OperationID != "CreatePost" || u.Dir != "services/post" {
			t.Errorf("%+v", u)
		}
		names[u.Name] = true
	}
	if len(got) != 3 || !names["title"] || !names["tag"] || !names[""] {
		t.Fatalf("%+v", got)
	}
}
