//ff:func feature=features type=test control=sequence
//ff:what ParseDir — 지정 없으면 specs의 features.yaml, 지정하면 그 파일·폴더. 없으면 그 경로로 FTP-001과 경우별 안내
package features

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseDir(t *testing.T) {
	dir := t.TempDir()
	_, diags := ParseDir(dir, "")
	expectDiags(t, diags, "FTP-001 0:0")
	if diags[0].File != filepath.Join(dir, FileName) || !strings.Contains(diags[0].Advice, "manifest.yaml (features: features/)") {
		t.Errorf("default: %+v", diags[0])
	}
	_, diags = ParseDir(dir, "catalog")
	expectDiags(t, diags, "FTP-001 0:0")
	if diags[0].File != filepath.Join(dir, "catalog") || !strings.Contains(diags[0].Advice, "fix the features path") {
		t.Errorf("declared: %+v", diags[0])
	}
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(exampleFeatures()), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, diags := ParseDir(dir, "")
	expectDiags(t, diags)
	if doc.Features[1].ID != "account" {
		t.Errorf("doc: %+v", doc.Features)
	}
	split := writeFiles(t, splitExample())
	doc, diags = ParseDir(filepath.Dir(split), filepath.Base(split))
	expectDiags(t, diags)
	if len(doc.Features) != 2 || doc.Source.File != split {
		t.Errorf("folder: %+v", doc.Source)
	}
}
