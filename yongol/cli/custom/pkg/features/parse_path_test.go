//ff:func feature=features type=test control=sequence
//ff:what ParsePath — 없는 경로는 FTP-001, .yaml 파일은 ParseFile(이름 자유), .yaml 아닌 파일(.yml 포함)은 FTP-010, 폴더는 파일들을 합친다(manifest.yaml이 있으면 FTP-011)
package features

import (
	"path/filepath"
	"testing"
)

func TestParsePath(t *testing.T) {
	dir := writeFiles(t, map[string]string{FileName: exampleFeatures(), "any/name.yaml": exampleFeatures(), "f.yml": exampleFeatures()})
	doc, diags := ParsePath(filepath.Join(dir, "missing"))
	expectDiags(t, diags, "FTP-001 0:0")
	if doc != nil {
		t.Errorf("missing: %+v", doc)
	}
	doc, diags = ParsePath(filepath.Join(dir, FileName))
	expectDiags(t, diags)
	if doc.Source.File != filepath.Join(dir, FileName) || len(doc.Features) != 2 {
		t.Errorf("file: %+v", doc.Source)
	}
	doc, diags = ParsePath(filepath.Join(dir, "any", "name.yaml"))
	expectDiags(t, diags)
	if len(doc.Features) != 2 {
		t.Errorf("any name: %+v", doc.Source)
	}
	doc, diags = ParsePath(filepath.Join(dir, "f.yml"))
	expectDiags(t, diags, "FTP-010 0:0")
	if doc != nil || diags[0].Advice == "" {
		t.Errorf(".yml: %+v %+v", doc, diags)
	}
	doc, diags = ParsePath(filepath.Join(dir, "any"))
	expectDiags(t, diags)
	if doc.Source.File != filepath.Join(dir, "any") || len(doc.Features) != 2 {
		t.Errorf("folder: %+v", doc.Source)
	}
	specs := writeFiles(t, map[string]string{"manifest.yaml": "features: features.yaml\n", FileName: exampleFeatures()})
	_, diags = ParsePath(specs)
	expectDiags(t, diags, "FTP-011 0:0")
}
