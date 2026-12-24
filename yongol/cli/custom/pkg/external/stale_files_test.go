//ff:func feature=external type=test control=sequence
//ff:what Generate 남은 파일 시험 — 표식으로 시작하는 옛 생성 파일만 Stale로 알리고 지우지 않는다
package external

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// TestGenerateStale checks that a generated file no longer written is
// reported, a user file is not, and neither is removed.
func TestGenerateStale(t *testing.T) {
	out := filepath.Join(t.TempDir(), "escrow")
	_ = os.MkdirAll(out, 0o755)
	old := filepath.Join(out, "old_op.go")
	_ = os.WriteFile(old, []byte(marker+"\n\npackage escrow\n"), 0o644)
	_ = os.WriteFile(filepath.Join(out, "mine.go"), []byte("package escrow\n"), 0o644)
	rep, err := Generate("testdata/escrow.openapi.yaml", out)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(rep.Stale, []string{old}) {
		t.Errorf("Stale = %v", rep.Stale)
	}
	if _, err := os.Stat(old); err != nil {
		t.Error(err)
	}
}
