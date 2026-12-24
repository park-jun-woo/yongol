//ff:func feature=style type=test control=sequence
//ff:what workspace.write 시험 — 사본을 하위 폴더까지 만들어 쓰고, 폴더를 못 만들거나 파일을 못 쓰면 오류
package style

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWorkspaceWrite(t *testing.T) {
	dir := t.TempDir()
	a, b := &Sheet{}, &Sheet{}
	w := &workspace{dir: dir, sheets: []*Sheet{a, b},
		path: map[*Sheet]string{a: filepath.Join(dir, "style.css"), b: filepath.Join(dir, "nested", "deeper", "style.css")},
		buf:  map[*Sheet][]byte{a: []byte("top"), b: []byte("nested")}}
	if err := w.write(); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(w.path[b])
	if err != nil || string(got) != "nested" {
		t.Errorf("nested copy %q, %v", got, err)
	}
	w.path[b] = filepath.Join(w.path[a], "x.css")
	if err := w.write(); err == nil {
		t.Error("directory under a file: no error")
	}
	w.path[b] = filepath.Join(dir, "nested")
	if err := w.write(); err == nil {
		t.Error("writing over a directory: no error")
	}
}
