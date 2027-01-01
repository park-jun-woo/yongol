//ff:func feature=manifest type=test control=sequence
//ff:what ParseFile — 없는 경로는 Document 없이 MFP-001 하나, 있는 파일은 경로를 Source.File과 진단 파일로 쓴다
package manifest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "nope", "manifest.yaml")
	doc, diags := ParseFile(missing)
	if doc != nil {
		t.Errorf("unreadable file must give no document")
	}
	expectDiags(t, diags, "MFP-001 0:0")
	if diags[0].File != missing {
		t.Errorf("MFP-001 file %q, want %q", diags[0].File, missing)
	}
	_, readErr := os.ReadFile(missing)
	if readErr == nil {
		t.Fatal("missing fixture unexpectedly readable")
	}
	expectMessage(t, diags, 0, readErr.Error())
	path := filepath.Join(t.TempDir(), "m.yaml")
	if err := os.WriteFile(path, []byte("kind: Project\nkindd: x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	doc, diags = ParseFile(path)
	expectDiags(t, diags, "MFP-003 2:1")
	if doc.Source.File != path || diags[0].File != path || doc.Manifest.Kind != "Project" {
		t.Errorf("file %q / %q, kind %q", doc.Source.File, diags[0].File, doc.Manifest.Kind)
	}
}
