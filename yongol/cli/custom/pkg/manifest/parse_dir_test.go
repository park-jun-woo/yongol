//ff:func feature=manifest type=test control=sequence
//ff:what ParseDir — specs 폴더의 manifest.yaml을 읽고, 없으면 그 경로로 MFP-001
package manifest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseDir(t *testing.T) {
	dir := t.TempDir()
	_, diags := ParseDir(dir)
	expectDiags(t, diags, "MFP-001 0:0")
	want := filepath.Join(dir, "manifest.yaml")
	if diags[0].File != want {
		t.Errorf("MFP-001 file %q, want %q", diags[0].File, want)
	}
	if err := os.WriteFile(want, []byte("apiVersion: yongol/v1\nkind: Project\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	doc, diags := ParseDir(dir)
	expectDiags(t, diags)
	if doc.Source.File != want || doc.Manifest.APIVersion != "yongol/v1" {
		t.Errorf("file %q, apiVersion %q", doc.Source.File, doc.Manifest.APIVersion)
	}
}
