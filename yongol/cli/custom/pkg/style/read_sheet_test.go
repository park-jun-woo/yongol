//ff:func feature=style type=test control=iteration dimension=1
//ff:what readSheet — 없는 시트(폴더 포함)는 Advice를 단 CSP-001 하나, 있는 시트는 ParseFile로 읽는가
package style

import (
	"path/filepath"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestReadSheet(t *testing.T) {
	dir := rbWriteSpecs(t, map[string]string{"style.css": "@import \"tailwindcss\";\n.x {}\n", "dir.css/": ""})
	for _, name := range []string{"missing.css", "dir.css"} {
		path := filepath.Join(dir, name)
		s, diags := readSheet(path, "fix it")
		want := diagnostic.Diagnostic{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeRead, Message: "style sheet not found", Advice: "fix it"}
		if s != nil || len(diags) != 1 || !diagnostic.Equal(diags[0], want) {
			t.Errorf("%s: sheet %v, diagnostics %+v", name, s, diags)
		}
	}
	path := filepath.Join(dir, FileName)
	s, diags := readSheet(path, "fix it")
	expectDiags(t, diags, "CSP-003 2:1")
	if s == nil || s.File != path || diags[0].Advice == "fix it" {
		t.Errorf("sheet %+v, diagnostics %v", s, diags)
	}
}
