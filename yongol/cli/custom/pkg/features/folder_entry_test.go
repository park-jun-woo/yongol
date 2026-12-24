//ff:func feature=features type=test control=iteration dimension=1
//ff:what folderEntry — .yaml은 읽고 .md는 무시(진단 없음), manifest.yaml은 FTP-011, .yml·.txt 등은 FTP-012로 읽지 않는다
package features

import "testing"

func TestFolderEntry(t *testing.T) {
	for path, want := range map[string]string{"f/a.yaml": "", "f/README.md": "", "f/x/manifest.yaml": CodeFolderManifest, "f/a.yml": CodeFolderStray, "f/notes.txt": CodeFolderStray} {
		read, diags := folderEntry(path)
		if want == "" && (len(diags) != 0 || read != (path == "f/a.yaml")) {
			t.Errorf("%s: read %v, %v", path, read, diags)
		}
		if want != "" && (read || len(diags) != 1 || diags[0].Code != want || diags[0].File != path || diags[0].Level != "check" || diags[0].Advice == "") {
			t.Errorf("%s: read %v, %v", path, read, diags)
		}
	}
}
