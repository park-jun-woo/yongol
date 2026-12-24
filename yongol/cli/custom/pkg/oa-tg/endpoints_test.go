//ff:func feature=oatg type=test control=sequence
//ff:what endpoints — op 이름인 흐름 문서 업무를 폴더·이름 위치로, 자원 문서·op 아닌 업무는 뺀다
package oatg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

func TestEndpoints(t *testing.T) {
	flow := parseDoc(t, "services/post/CreatePost.md", testDoc("CreatePost", "`response`.`NoContent` 한다"))
	other := parseDoc(t, "services/post/Helper.md", testDoc("Helper", "`response`.`NoContent` 한다"))
	res := parseDoc(t, "resources/DeletePost.md", testDoc("DeletePost", "`response`.`NoContent` 한다"))
	res.Kind = tangdown.KindResource
	got := endpoints(&tangdown.Set{Docs: []*tangdown.Document{flow, other, res, nil}}, opIndex(testOps(t)))
	if len(got) != 1 || got[0].Op.Op.OperationID != "CreatePost" || got[0].Dir != "services/post" || got[0].Pos.File != "services/post/CreatePost.md" || got[0].Pos.Line != 10 {
		t.Fatalf("%+v", got)
	}
}
