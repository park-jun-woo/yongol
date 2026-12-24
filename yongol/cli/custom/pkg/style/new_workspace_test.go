//ff:func feature=style type=test control=sequence
//ff:what newWorkspace 시험 — 앱 시트 사본을 앱 폴더 기준 상대 경로대로 쓰고(원본과 바이트를 나누지 않음), 쓰지 못하면 오류
package style

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewWorkspace(t *testing.T) {
	set := bdSet(t, "@import \"tailwindcss\";\n")
	dir := t.TempDir()
	w, err := newWorkspace(set, dir)
	if err != nil {
		t.Fatal(err)
	}
	if w.dir != dir || len(w.sheets) != 1 || w.sheets[0] != set.Shared {
		t.Fatalf("workspace %+v", w)
	}
	if w.path[set.Shared] != filepath.Join(dir, "style.css") {
		t.Errorf("paths %v", w.path)
	}
	got, err := os.ReadFile(w.path[set.Shared])
	if err != nil || string(got) != "@import \"tailwindcss\";\n" {
		t.Errorf("copy: %q, %v", got, err)
	}
	w.buf[set.Shared][0] = ' '
	if set.Shared.src[0] != '@' {
		t.Error("working copy shares bytes with the sheet")
	}
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := newWorkspace(set, file); err == nil {
		t.Error("copy under a file: no error")
	}
}
