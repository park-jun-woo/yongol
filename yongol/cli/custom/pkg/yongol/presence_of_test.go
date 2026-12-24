//ff:func feature=orchestrator type=test control=iteration dimension=1
//ff:what presenceOf 시험 — 없음, 파일, 빈 폴더, 내용 있는 폴더
package yongol

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPresenceOf(t *testing.T) {
	dir := writeTree(t, map[string]string{"a/f.txt": "x"})
	empty := filepath.Join(dir, "empty")
	if err := os.Mkdir(empty, 0o755); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]SSOTPresence{
		filepath.Join(dir, "none"):    SSOTAbsent,
		filepath.Join(dir, "a/f.txt"): SSOTPopulated,
		filepath.Join(dir, "a"):       SSOTPopulated,
		empty:                         SSOTDeclared,
	} {
		if got := presenceOf(path); got != want {
			t.Errorf("%s: got %v, want %v", path, got, want)
		}
	}
}
