//ff:func feature=features type=test-helper control=iteration dimension=1
//ff:what writeFiles — 임시 폴더에 파일들(상대 경로 → 내용)을 하위 폴더째 쓰고 그 폴더를 돌려준다
package features

import (
	"os"
	"path/filepath"
	"testing"
)

// writeFiles writes files (relative path → content) under a new temporary
// directory, creating sub-directories, and returns the directory.
func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}
