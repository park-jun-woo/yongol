//ff:func feature=tangdown type=test-helper control=sequence
//ff:what infraWrite — 시험용 파일을 상위 디렉터리와 함께 쓴다(실패하면 시험 실패)
package tangdown

import (
	"os"
	"path/filepath"
	"testing"
)

// infraWrite writes content to path, creating its parent directories.
func infraWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
