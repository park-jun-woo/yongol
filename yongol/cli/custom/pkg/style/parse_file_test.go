//ff:func feature=style type=test control=sequence
//ff:what ParseFile — 없는 파일은 CSP-001 하나로, 있는 파일은 경로를 File로 하여 읽는지 본다
package style

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseFile(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing", FileName)
	s, diags := ParseFile(missing)
	if s != nil || len(diags) != 1 {
		t.Fatalf("missing file: sheet %v, diagnostics %v", s, diags)
	}
	d := diags[0]
	if d.Code != CodeRead || d.Pos != (diagnostic.Pos{File: missing}) || d.Phase != diagnostic.PhaseParse || d.Level != diagnostic.LevelCheck || d.Message == "" {
		t.Errorf("missing file diagnostic %+v", d)
	}
	path := filepath.Join(dir, FileName)
	if err := os.WriteFile(path, []byte("@import \"tailwindcss\";\n.x {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, diags = ParseFile(path)
	expectDiags(t, diags, "CSP-003 2:1")
	if s == nil || s.File != path || len(s.Imports) != 1 || s.Imports[0].Pos.File != path || diags[0].File != path {
		t.Errorf("sheet %+v, diagnostics %v", s, diags)
	}
}
