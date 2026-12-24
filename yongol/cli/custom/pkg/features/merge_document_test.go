//ff:func feature=features type=test control=sequence
//ff:what mergeDocument — 테이블을 합치고 feature를 뒤에 붙이며 둘째 파일의 위치를 밀린 번호로 옮긴다. 겹친 테이블 진단을 돌려준다
package features

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestMergeDocument(t *testing.T) {
	doc := &Document{Source: &Source{File: "dir", Positions: map[string]diagnostic.Pos{}}}
	first, _ := Parse("a.yaml", []byte("tables:\n  posts: {name: 글}\nfeatures:\n  - {id: a}\n"))
	second, _ := Parse("b.yaml", []byte("tables:\n  posts: {name: 판매글}\nfeatures:\n  - {id: b}\n  - {id: c}\n"))
	expectDiags(t, mergeDocument(doc, first))
	diags := mergeDocument(doc, second)
	expectDiags(t, diags, "FTP-005 2:3")
	if len(doc.Features) != 3 || doc.Features[2].ID != "c" || doc.Tables["posts"].Name != "글" {
		t.Errorf("doc: %+v", doc)
	}
	if pos := doc.Source.At("features[2].id"); pos.File != "b.yaml" || pos.Line != 5 {
		t.Errorf("shifted position: %+v", pos)
	}
	if pos := doc.Source.At("features"); pos.File != "a.yaml" {
		t.Errorf("features key of the first file: %+v", pos)
	}
	if pos := doc.Source.At("tables.posts.name"); pos.File != "a.yaml" {
		t.Errorf("dropped table position: %+v", pos)
	}
}
