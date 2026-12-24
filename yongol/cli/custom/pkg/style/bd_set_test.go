//ff:func feature=style type=test-helper control=sequence
//ff:what bdSet — 임시 앱 폴더에 앱 시트를 쓰고 진단 없이 ParseDir로 읽는다
package style

import (
	"os"
	"path/filepath"
	"testing"
)

// bdSet writes src as <dir>/style.css of a temporary app folder and reads
// it with ParseDir. Any parse diagnostic fails the test.
func bdSet(t *testing.T, src string) *Set {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	set, diags := ParseDir(dir, Layout{})
	if len(diags) != 0 {
		t.Fatalf("unexpected parse diagnostics: %v", diags)
	}
	return set
}
