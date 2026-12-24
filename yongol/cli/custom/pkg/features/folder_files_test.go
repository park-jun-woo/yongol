//ff:func feature=features type=test control=sequence
//ff:what folderFiles — .yaml만 하위 폴더까지 경로 순으로, .md는 무시, manifest.yaml FTP-011, 그 밖의 파일(.yml·대문자 확장자 포함) FTP-012, 없는 폴더 FTP-001
package features

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestFolderFiles(t *testing.T) {
	dir := writeFiles(t, map[string]string{"b.yaml": "", "a/z.yaml": "", "a/manifest.yaml": "", "c.YAML": "", "d.yml": "", "a.yaml": "", "README.md": ""})
	files, diags := folderFiles(dir)
	want := []string{filepath.Join(dir, "a", "z.yaml"), filepath.Join(dir, "a.yaml"), filepath.Join(dir, "b.yaml")}
	if !slices.Equal(files, want) {
		t.Errorf("files: %v", files)
	}
	expectDiags(t, diags, "FTP-011 0:0", "FTP-012 0:0", "FTP-012 0:0")
	if diags[0].File != filepath.Join(dir, "a", "manifest.yaml") || diags[1].File != filepath.Join(dir, "c.YAML") || diags[2].File != filepath.Join(dir, "d.yml") || diags[1].Level != "check" {
		t.Errorf("reported: %+v", diags)
	}
	files, diags = folderFiles(filepath.Join(dir, "missing"))
	expectDiags(t, diags, "FTP-001 0:0")
	if len(files) != 0 {
		t.Errorf("missing: %v", files)
	}
}
