//ff:func feature=openapi type=test-helper control=sequence
//ff:what writeFile — 시험용 파일을 dir/name에 쓰고 경로를 준다
package openapi

import (
	"os"
	"path/filepath"
	"testing"
)

// writeFile writes body to dir/name (creating parent folders) and returns
// the path.
func writeFile(t *testing.T, dir, name, body string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}
