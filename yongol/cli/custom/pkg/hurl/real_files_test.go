//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what 실제 파일 — HURL_CORPUS(경로 목록)의 폴더마다 .hurl 파일을 모두 진단 없이 읽고 항목이 있다(없으면 건너뜀)
package hurl

import (
	"os"
	"path/filepath"
	"testing"
)

// TestRealFiles parses real test suites. HURL_CORPUS lists directories,
// separated like PATH; the test is skipped when it is unset, so the
// package does not depend on files outside the repository.
func TestRealFiles(t *testing.T) {
	list := os.Getenv("HURL_CORPUS")
	if list == "" {
		t.Skip("HURL_CORPUS is not set")
	}
	for _, dir := range filepath.SplitList(list) {
		files, diags := ParseDir(dir)
		if len(files) == 0 || len(diags) != 0 {
			t.Errorf("%s: %d files, diagnostics %v", dir, len(files), diags)
		}
		expectEntries(t, files)
	}
}
