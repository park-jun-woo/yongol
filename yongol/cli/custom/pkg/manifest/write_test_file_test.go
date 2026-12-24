//ff:func feature=manifest type=test-helper control=sequence
//ff:what writeTestFile — 시험용 파일을 쓴다(폴더도 만든다)
package manifest

import (
	"os"
	"path/filepath"
	"testing"
)

// writeTestFile writes data at path, making its folder.
func writeTestFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}
