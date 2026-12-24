//ff:func feature=hurl type=test control=sequence
//ff:what collectFiles — 하위 폴더 포함 .hurl 파일(대소문자 무시)을 이름 순으로, .hurl 이름 폴더·다른 파일은 빼고, 읽지 못한 폴더·없는 폴더는 HUP-001, .feature 파일은 HUP-004
package hurl

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCollectFiles(t *testing.T) {
	dir := t.TempDir()
	src := []byte("GET http://a\n")
	err := errors.Join(
		os.MkdirAll(filepath.Join(dir, "sub", "d.hurl"), 0o755),
		os.WriteFile(filepath.Join(dir, "b.hurl"), src, 0o644),
		os.WriteFile(filepath.Join(dir, "a.HURL"), src, 0o644),
		os.WriteFile(filepath.Join(dir, "notes.txt"), src, 0o644),
		os.WriteFile(filepath.Join(dir, "sub", "c.hurl"), src, 0o644),
		os.WriteFile(filepath.Join(dir, "sub", "login.Feature"), []byte("Feature: Login\n"), 0o644),
		os.WriteFile(filepath.Join(dir, "sub", "d.hurl", "e.txt"), src, 0o644),
	)
	if err != nil {
		t.Fatal(err)
	}
	locked := filepath.Join(dir, "locked")
	if err := os.Mkdir(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	if _, err := os.ReadDir(locked); err == nil {
		t.Skip("directory permissions are not enforced (running as root?)")
	}

	files, diags := collectFiles(dir)
	wantFiles := []string{filepath.Join(dir, "a.HURL"), filepath.Join(dir, "b.hurl"), filepath.Join(dir, "sub", "c.hurl")}
	if !slices.Equal(files, wantFiles) {
		t.Errorf("collectFiles files = %q, want %q", files, wantFiles)
	}
	feature := filepath.Join(dir, "sub", "login.Feature")
	wantDiags := []diagnostic.Diagnostic{
		{Pos: diagnostic.Pos{File: locked}, Phase: diagnostic.PhaseParse, Code: CodeRead, Level: diagnostic.LevelCheck, Message: "open " + locked + ": permission denied"},
		{Pos: diagnostic.Pos{File: feature}, Phase: diagnostic.PhaseParse, Code: CodeFeatureFile, Level: diagnostic.LevelCheck, Message: "Gherkin .feature file is not read: yongol runs only .hurl tests", Advice: "Rewrite the scenarios as .hurl requests and asserts, then delete the .feature file"},
	}
	if !slices.EqualFunc(diags, wantDiags, diagnostic.Equal) {
		t.Errorf("collectFiles diags = %v, want %v", diags, wantDiags)
	}

	missing := filepath.Join(dir, "missing")
	files, diags = collectFiles(missing)
	wantDiags = []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: missing}, Phase: diagnostic.PhaseParse, Code: CodeRead, Level: diagnostic.LevelCheck, Message: "lstat " + missing + ": no such file or directory"}}
	if files != nil || !slices.EqualFunc(diags, wantDiags, diagnostic.Equal) {
		t.Errorf("collectFiles(missing) = %q, %v; want no files, %v", files, diags, wantDiags)
	}

	files, diags = collectFiles(filepath.Join(dir, "b.hurl"))
	if !slices.Equal(files, []string{filepath.Join(dir, "b.hurl")}) || diags != nil {
		t.Errorf("collectFiles(file) = %q, %v; want the file itself, no diagnostics", files, diags)
	}
}
