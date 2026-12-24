//ff:func feature=oatg type=test control=sequence
//ff:what OATGV-001 — 진단 주입은 request만 허용하고 기존 요청 입력을 덮어쓰지 않는다
package oatg

import (
	"strings"
	"testing"
)

func TestCatalog(t *testing.T) {
	in := testInput(t, "CreatePost", "{a: 맥락[\"request\"][\"catalog\"], b: 맥락[\"query\"][\"catalog\"]} 로 `모델`.`PostCreate` 한다")
	if ds := oatgv001RequestNameUnknown(in); len(ds) != 2 {
		t.Fatal(ds)
	}
	in.Catalogs = map[string]bool{"CreatePost": true}
	if ds := oatgv001RequestNameUnknown(in); len(ds) != 1 || !strings.Contains(ds[0].Message, "query") {
		t.Fatal(ds)
	}
	schema := bodySchema(in.Endpoints[0].Op.Op)
	schema.Properties["catalog"] = schema.Properties["title"]
	if ds := oatgv001RequestNameUnknown(in); len(ds) != 2 || !strings.Contains(ds[0].Message, "reserves") {
		t.Fatal(ds)
	}
}
