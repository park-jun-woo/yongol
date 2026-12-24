//ff:func feature=generate type=test control=sequence
//ff:what copyFile 시험 — 복사, 원본이 없거나 대상 폴더를 못 만들면 오류
package generate

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCopyFile(t *testing.T) {
	dir := writeTree(t, map[string]string{"a": "x", "file": "y"})
	if err := copyFile(filepath.Join(dir, "a"), filepath.Join(dir, "d/b")); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "d/b")); string(b) != "x" {
		t.Fatalf("copied %q", b)
	}
	if err := copyFile(filepath.Join(dir, "none"), filepath.Join(dir, "c")); err == nil {
		t.Fatal("missing src: want an error")
	}
	if err := copyFile(filepath.Join(dir, "a"), filepath.Join(dir, "file/c")); err == nil {
		t.Fatal("dst under a file: want an error")
	}
}
