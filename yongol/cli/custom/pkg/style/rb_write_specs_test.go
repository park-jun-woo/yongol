//ff:func feature=style type=test-helper control=iteration dimension=1
//ff:what rbWriteSpecs — 임시 폴더에 specs 트리(상대 경로 → 내용, "/"로 끝나면 폴더)를 만든다
package style

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// rbWriteSpecs writes files (relative path → content) under a new temp
// directory and returns it. A path ending in "/" makes a directory (holding .keep).
func rbWriteSpecs(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for rel, body := range files {
		path := filepath.Join(dir, rel)
		if strings.HasSuffix(rel, "/") {
			path = filepath.Join(path, ".keep")
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}
