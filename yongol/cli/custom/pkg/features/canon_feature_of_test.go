//ff:func feature=features type=test control=sequence
//ff:what canonFeatureOf — op를 op 순으로 정렬하고, data가 가리키는 정의된 테이블만 키 순서로 담는다
package features

import "testing"

func TestCanonFeatureOf(t *testing.T) {
	doc := mustParse(t, exampleFeatures())
	f := doc.Features[0]
	f.Ops = append([]Op{{OperationID: "ZetaOp", Data: map[string]CRUD{"ghosts": "R"}}}, f.Ops...)
	got := canonFeatureOf(doc, f)
	if got.ID != "post" || got.Name != "판매글" || got.Desc == "" {
		t.Errorf("fields: %+v", got)
	}
	if len(got.Ops) != 3 || got.Ops[0].Op != "CreatePost" || got.Ops[1].Op != "ListPosts" || got.Ops[2].Op != "ZetaOp" || !got.Ops[1].Public || got.Ops[0].Data["post_images"] != "C" {
		t.Errorf("ops: %+v", got.Ops)
	}
	if len(got.Tables) != 2 || got.Tables[0].Key != "post_images" || got.Tables[1].Key != "posts" || got.Tables[1].Name != "판매글" {
		t.Errorf("tables (undefined ghosts left out, users not used): %+v", got.Tables)
	}
	empty := canonFeatureOf(doc, Feature{ID: "x"})
	if empty.Ops == nil || len(empty.Ops) != 0 || len(empty.Tables) != 0 {
		t.Errorf("empty feature: %+v", empty)
	}
}
