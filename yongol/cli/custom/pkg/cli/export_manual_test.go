//ff:func feature=cli type=test control=sequence
//ff:what exportManual — 단일 매뉴얼 복사와 매뉴얼 수가 맞지 않을 때 기존 출력 보존
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExportManual(t *testing.T) {
	arts := t.TempDir()
	out := filepath.Join(t.TempDir(), "docs", "manual.md")
	if err := exportManual(arts, out); err == nil {
		t.Fatal("missing manual")
	}
	if err := os.WriteFile(filepath.Join(arts, "tool-manual.md"), []byte("first"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := exportManual(arts, out); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(arts, "second-manual.md"), []byte("second"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := exportManual(arts, out); err == nil {
		t.Fatal("ambiguous manual")
	}
	if got, err := os.ReadFile(out); err != nil || string(got) != "first" {
		t.Fatalf("manual %q, %v", got, err)
	}
}
