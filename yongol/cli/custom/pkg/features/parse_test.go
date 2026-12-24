//ff:func feature=features type=test control=sequence
//ff:what Parse — 사양 예시를 모델로 읽고 키·항목 위치를 적으며, 빈 파일은 빈 Document, 모르는 키(최상위 roles 포함)·타입 오류는 진단하되 읽은 것은 남긴다
package features

import (
	"testing"
)

func TestParse(t *testing.T) {
	doc := mustParse(t, exampleFeatures())
	posts := doc.Tables["posts"]
	if len(doc.Tables) != 3 || posts.Name != "판매글" || posts.HasMany[0] != "post_images" || posts.BelongsTo[0] != "users" || len(posts.States) != 3 || posts.States[0].Name != "판매중" || posts.States[1].Next[1] != "거래완료" || posts.States[2].Name != "거래완료" || posts.States[2].Next == nil {
		t.Errorf("tables: %+v", doc.Tables)
	}
	f := doc.Features[0]
	if len(doc.Features) != 2 || f.ID != "post" || f.Name != "판매글" || len(f.Ops) != 2 {
		t.Errorf("features: %+v", doc.Features)
	}
	op := f.Ops[0]
	if op.OperationID != "CreatePost" || op.Path != "POST /api/v1/posts" || op.Desc != "판매글을 올린다" || op.Data["posts"] != "C" || op.Data["post_images"] != "C" || op.Public || !f.Ops[1].Public {
		t.Errorf("op: %+v", op)
	}
	if doc.Features[1].Ops[1].Data != nil {
		t.Errorf("no data must stay nil: %+v", doc.Features[1].Ops[1])
	}
	expectPos(t, doc.Source, "", 1, 1)
	expectPos(t, doc.Source, "tables.posts.states.예약중", 6, 38)    // "    states: {" is 13 bytes, "판매중: [예약중], " 24
	expectPos(t, doc.Source, "tables.posts.states.예약중[1]", 6, 61) // then "예약중: [판매중, " is 23
	expectPos(t, doc.Source, "features[1]", 27, 5)
	expectPos(t, doc.Source, "features[0].ops[0].data.post_images", 21, 26)

	empty, diags := Parse("features.yaml", []byte("# nothing yet\n"))
	expectDiags(t, diags)
	if empty.Tables != nil || empty.Features != nil || empty.Source.File != "features.yaml" {
		t.Errorf("empty: %+v", empty)
	}

	doc, diags = Parse("features.yaml", []byte("tables:\n  posts: {name: 판매글, table: x}\nfeatures:\n  - id: post\n    ops: {op: X}\n"))
	expectDiags(t, diags, "FTP-003 2:28", "FTP-004 5:10")
	expectMessage(t, diags, 0, `unknown key "table" in tables.posts; known keys: belongs_to, has_many, name, states`)
	expectMessage(t, diags, 1, `features[0].ops must be a list, got a mapping`)
	if doc.Tables["posts"].Name != "판매글" || doc.Features[0].ID != "post" {
		t.Errorf("what could be read must be kept: %+v", doc)
	}

	// roles is not a catalog key (the role vocabulary is in manifest.yaml): an unknown key like any other
	_, diags = Parse("features.yaml", []byte("roles: []\nfeatures: []\n"))
	expectDiags(t, diags, "FTP-003 1:1")
	expectMessage(t, diags, 0, `unknown key "roles" in the document; known keys: features, tables`)
}
