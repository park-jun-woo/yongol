//ff:func feature=features type=test control=sequence
//ff:what readDocuments — 둘째 문서부터 "---" 줄에 FTP-006(첫 문서는 읽는다), 문법 오류는 FTP-002(yaml.v3가 준 줄 번호)이고 아무것도 읽지 않는다
package features

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestReadDocuments(t *testing.T) {
	doc, diags := Parse("features.yaml", []byte("tables: {posts: {name: a}}\n---\ntables: {}\n---\n"))
	expectDiags(t, diags, "FTP-006 2:1", "FTP-006 4:1")
	expectMessage(t, diags, 0, "must hold one YAML document")
	if doc.Tables["posts"].Name != "a" || diags[0].Phase != diagnostic.PhaseParse {
		t.Errorf("first document must be read: %+v, phase %q", doc.Tables, diags[0].Phase)
	}

	doc, diags = Parse("features.yaml", []byte("tables:\n  posts:\n    name: a\n      x: y\n"))
	expectDiags(t, diags, "FTP-002 4:0")
	expectMessage(t, diags, 0, "line 4: mapping values are not allowed")
	if diags[0].File != "features.yaml" || doc.Tables != nil || len(doc.Source.Positions) != 0 {
		t.Errorf("syntax error: file %q, tables %v, positions %v", diags[0].File, doc.Tables, doc.Source.Positions)
	}

	_, diags = Parse("features.yaml", []byte("tables: {}\n---\ntables: [\n"))
	expectDiags(t, diags, "FTP-002 3:0")

	_, diags = Parse("features.yaml", []byte("tables: *nowhere\n"))
	expectDiags(t, diags, "FTP-002 0:0") // yaml.v3 gives no line for an unknown anchor
	expectMessage(t, diags, 0, "unknown anchor")
}
