//ff:func feature=features type=test control=sequence
//ff:what ParseFile — 파일을 읽어 Parse(위치의 파일 이름은 그 경로), 읽을 수 없으면 FTP-001과 nil
package features

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f.yaml")
	if err := os.WriteFile(path, []byte(exampleFeatures()), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, diags := ParseFile(path)
	expectDiags(t, diags)
	if len(doc.Features) != 2 || doc.Source.File != path || doc.Source.At("tables.posts").File != path {
		t.Errorf("doc: %+v", doc.Source)
	}
	doc, diags = ParseFile(filepath.Join(t.TempDir(), "none.yaml"))
	expectDiags(t, diags, "FTP-001 0:0")
	expectMessage(t, diags, 0, "no such file")
	if doc != nil {
		t.Errorf("doc must be nil: %+v", doc)
	}
}
