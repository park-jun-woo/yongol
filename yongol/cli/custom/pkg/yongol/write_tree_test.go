//ff:func feature=orchestrator type=test-helper control=iteration dimension=1
//ff:what writeTree — 임시 폴더에 상대 경로 → 내용 파일들을 쓰고 그 폴더를 돌려준다
package yongol

import (
	"os"
	"path/filepath"
	"testing"
)

// writeTree writes files (path relative to a new temporary directory →
// content) and returns the directory.
func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, src := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}
