//ff:func feature=tangdown type=test-helper control=sequence
//ff:what ruleGlob — 패턴에 맞는 시험 파일 경로를 돌려준다(없으면 시험 실패)
package tangdown

import (
	"path/filepath"
	"testing"
)

// ruleGlob returns the files matching pattern and fails the test when
// there are none.
func ruleGlob(t *testing.T, pattern string) []string {
	t.Helper()
	files, err := filepath.Glob(pattern)
	if err != nil || len(files) == 0 {
		t.Fatalf("glob %s: %v (%d files)", pattern, err, len(files))
	}
	return files
}
