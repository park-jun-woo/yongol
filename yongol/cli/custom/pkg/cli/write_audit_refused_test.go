//ff:func feature=cli type=test control=iteration dimension=1
//ff:what writeAudit — SPECS·ROOT 안(링크와 링크/.. 경유 포함), 없는 폴더, 링크인 출력, 빈 자료를 거부하고 파일을 만들지 않는다
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteAuditRefused(t *testing.T) {
	base := writeTree(t, map[string]string{"specs/d/x": "", "root/d/x": "", "ext/x": ""})
	specs, root, ext := filepath.Join(base, "specs"), filepath.Join(base, "root"), filepath.Join(base, "ext")
	for link, target := range map[string]string{"todir": filepath.Join(root, "d"), "tofile": filepath.Join(ext, "made")} {
		if err := os.Symlink(target, filepath.Join(ext, link)); err != nil {
			t.Fatal(err)
		}
	}
	for _, out := range []string{
		"", ext + "/", filepath.Join(specs, "made"), filepath.Join(specs, "d", "made"), filepath.Join(root, "made"),
		filepath.Join(ext, "todir", "made"), filepath.Join(ext, "tofile"), filepath.Join(ext, "missing", "made"),
		ext + "/todir/../made", ext + "/missing/../made",
	} {
		if err := writeAudit(specs, root, out, []byte("x")); err == nil {
			t.Errorf("%q: no error", out)
		}
	}
	if err := writeAudit(specs, root, filepath.Join(ext, "made"), nil); err == nil {
		t.Error("no data: no error")
	}
	for _, dir := range []string{base, specs, root, ext, filepath.Join(specs, "d"), filepath.Join(root, "d")} {
		if _, err := os.Lstat(filepath.Join(dir, "made")); !os.IsNotExist(err) {
			t.Errorf("%s: made exists: %v", dir, err)
		}
	}
}
