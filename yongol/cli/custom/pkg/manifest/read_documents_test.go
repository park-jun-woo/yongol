//ff:func feature=manifest type=test control=sequence
//ff:what readDocuments — 둘째 문서부터 "---" 줄에 MFP-006(첫 문서는 읽는다), 문법 오류는 MFP-002(yaml.v3가 준 줄 번호)이고 아무것도 읽지 않는다
package manifest

import "testing"

func TestReadDocuments(t *testing.T) {
	doc, diags := Parse("manifest.yaml", []byte("kind: Project\n---\nkind: Other\n---\n"))
	expectDiags(t, diags, "MFP-006 2:1", "MFP-006 4:1")
	expectMessage(t, diags, 0, "must hold one YAML document")
	if doc.Manifest.Kind != "Project" {
		t.Errorf("first document must be read, got kind %q", doc.Manifest.Kind)
	}
	doc, diags = Parse("manifest.yaml", []byte("kind: Project\nbackend:\n  lang: go\n    module: x\n"))
	expectDiags(t, diags, "MFP-002 4:0")
	expectMessage(t, diags, 0, "line 4: mapping values are not allowed")
	if diags[0].File != "manifest.yaml" || doc.Manifest.Kind != "" || len(doc.Source.Positions) != 0 {
		t.Errorf("syntax error: file %q, kind %q, positions %v", diags[0].File, doc.Manifest.Kind, doc.Source.Positions)
	}
	_, diags = Parse("manifest.yaml", []byte("kind: Project\n---\nkind: [\n"))
	expectDiags(t, diags, "MFP-002 3:0")
	_, diags = Parse("manifest.yaml", []byte("kind: *nowhere\n"))
	expectDiags(t, diags, "MFP-002 0:0") // yaml.v3 gives no line for an unknown anchor
	expectMessage(t, diags, 0, "unknown anchor")
}
