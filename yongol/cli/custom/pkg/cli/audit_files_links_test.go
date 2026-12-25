//ff:func feature=cli type=test control=iteration dimension=1
//ff:what auditFiles — 루트 자신·파일·폴더가 링크거나, 루트가 파일이거나 없거나, 소켓이 있으면 거부
package cli

import (
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestAuditFilesLinks(t *testing.T) {
	src := writeTree(t, map[string]string{"d/x": "x"})
	file, dir, sock := writeTree(t, map[string]string{"a": "a"}), writeTree(t, map[string]string{"a": "a"}), writeTree(t, map[string]string{"a": "a"})
	root := filepath.Join(t.TempDir(), "root")
	for link, target := range map[string]string{
		filepath.Join(file, "l"): "a",
		filepath.Join(dir, "l"):  filepath.Join(src, "d"),
		root:                     src,
	} {
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(sock) // a socket path must stay short
	l, err := net.Listen("unix", "s")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	for _, bad := range []string{file, dir, sock, root, root + "/", filepath.Join(src, "d", "x"), filepath.Join(src, "missing"), ""} {
		if got, err := auditFiles(bad); err == nil || got != nil {
			t.Errorf("%q: %+v %v", bad, got, err)
		}
	}
}
