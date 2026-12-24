//ff:func feature=oatg type=test control=sequence
//ff:what boundExecs — op 이름 업무의 do 문만 op에 묶고, op 없는 업무·nil·파싱 실패 문서는 건너뛴다
package oatg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

func TestBoundExecs(t *testing.T) {
	ops := testOps(t)
	create := parseDoc(t, "services/post/CreatePost.md", testDoc("CreatePost", "`response`.`NoContent` 한다", "{title: \"a\"} 로 `모델`.`PostCreate` 한다"))
	other := parseDoc(t, "services/post/Nope.md", testDoc("Nope", "`response`.`NoContent` 한다"))
	set := &tangdown.Set{Docs: []*tangdown.Document{nil, {Path: "services/post/Bad.md"}, create, other}}
	got := boundExecs(set, opIndex(ops))
	if len(got) != 2 || got[0].Op.ID != "CreatePost" || got[0].Package != responsePackage || got[1].Package != "yongol/model" || got[1].Doc != create {
		t.Fatalf("%+v", got)
	}
}
