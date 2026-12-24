//ff:func feature=cli type=test control=sequence
//ff:what realPath — 상대 경로·심볼릭 링크를 같은 절대 경로로 풀고, 없는 경로는 오류
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRealPath(t *testing.T) {
	dir := writeTree(t, map[string]string{"d/x": ""})
	want, err := realPath(filepath.Join(dir, "d"))
	if err != nil || !filepath.IsAbs(want) {
		t.Fatalf("%q %v", want, err)
	}
	link := filepath.Join(t.TempDir(), "l")
	if err := os.Symlink(filepath.Join(dir, "d"), link); err != nil {
		t.Fatal(err)
	}
	if got, err := realPath(link); err != nil || got != want {
		t.Errorf("link: %q %v, want %q", got, err, want)
	}
	if _, err := realPath(filepath.Join(dir, "missing")); err == nil {
		t.Error("missing: no error")
	}
}
