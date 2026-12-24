//ff:func feature=oatg type=test control=sequence
//ff:what refReads — op 문서의 두 단계 request·query 읽기만 op에 묶는다(한 단계·다른 루트·op 없는 문서·자원 문서는 뺀다)
package oatg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

func TestRefReads(t *testing.T) {
	steps := "{a: 맥락[\"request\"][\"title\"], b: 맥락[\"query\"][\"tag\"], c: 맥락[\"request\"], d: 맥락[\"client\"][\"ip\"]} 로 `모델`.`PostCreate` 한다"
	create := parseDoc(t, "services/post/CreatePost.md", testDoc("CreatePost", steps))
	other := parseDoc(t, "services/post/Nope.md", testDoc("Nope", steps))
	resource := parseDoc(t, "services/post/CreatePost.md", testDoc("CreatePost", steps))
	resource.Kind = tangdown.KindResource
	got := refReads(&tangdown.Set{Docs: []*tangdown.Document{create, other, resource}}, opIndex(testOps(t)))
	if len(got) != 2 || got[0].Root != "request" || got[0].Name != "title" || got[1].Root != "query" || got[1].Op.ID != "CreatePost" || got[0].Pos.Line != 11 {
		t.Fatalf("%+v", got)
	}
}
