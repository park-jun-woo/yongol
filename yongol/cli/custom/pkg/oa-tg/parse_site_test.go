//ff:func feature=oatg type=test-helper control=iteration dimension=1
//ff:what parseSite — 시험용 STML 파일들(상대 경로 → 원문)을 임시 폴더에 쓰고 stml.ParseDir로 읽는다(check 진단이 있으면 실패)
package oatg

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/stml"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseSite writes files (relative path to source) to a temporary frontend
// directory, reads it with stml.ParseDir and fails the test on a
// check-level parse diagnostic.
func parseSite(t *testing.T, files map[string]string) *stml.Site {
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
	site, diags := stml.ParseDir(dir)
	if !diagnostic.Generable(diags) {
		t.Fatalf("stml parse: %v", diags)
	}
	return site
}
