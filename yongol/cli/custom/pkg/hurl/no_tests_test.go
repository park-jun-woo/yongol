//ff:func feature=hurl type=test control=sequence
//ff:what noTests — .hurl 없는 폴더(다른 파일만 있어도)는 HUL-001 lint, .hurl이 있거나 읽지 못한 폴더(HUP-001)는 없음
package hurl

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestNoTests(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	files, diags := ParseDir(dir)
	want := []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: dir}, Phase: diagnostic.PhaseValidate, Code: CodeNoTests, Level: diagnostic.LevelLint, Message: "tests directory holds no .hurl file", Advice: "add the .hurl tests (at least smoke.hurl), or remove the empty tests directory"}}
	if len(files) != 0 || !slices.EqualFunc(diags, want, diagnostic.Equal) {
		t.Fatalf("empty dir: %v, %v", files, diags)
	}
	if got := noTests(dir, []string{filepath.Join(dir, "smoke.hurl")}, nil); got != nil {
		t.Errorf("with a file: %v", got)
	}
	read := []diagnostic.Diagnostic{{Code: CodeRead}}
	if got := noTests(dir, nil, read); got != nil {
		t.Errorf("unreadable: %v", got)
	}
	if _, diags := ParseDir(filepath.Join(dir, "missing")); len(diags) != 1 || diags[0].Code != CodeRead {
		t.Errorf("missing dir: %v", diags)
	}
}
