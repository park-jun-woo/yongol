//ff:func feature=generate type=test-helper control=sequence
//ff:what readTree — 폴더 아래 파일을 모두 읽어 상대 경로 → 내용으로 돌려준다
package generate

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// readTree reads every file under dir into a map from its slash path
// relative to dir to its content.
func readTree(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		src, err := os.ReadFile(path)
		rel, _ := filepath.Rel(dir, path)
		out[filepath.ToSlash(rel)] = string(src)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
