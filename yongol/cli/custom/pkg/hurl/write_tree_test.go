//ff:func feature=hurl type=test-helper control=iteration dimension=1
//ff:what writeTree — 이름(하위 폴더 포함)→내용 지도대로 dir 아래에 파일을 만든다
package hurl

import (
	"os"
	"path/filepath"
	"testing"
)

// writeTree writes files (relative name → content) under dir, creating
// sub-directories as needed.
func writeTree(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
