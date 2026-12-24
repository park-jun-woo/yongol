//ff:func feature=tangdown type=test control=sequence
//ff:what ParseFile — 못 읽는 파일은 원문 없는 문서와 YGP-001, 읽히면 Parse 결과
package tangdown

import (
	"path/filepath"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseFile(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.md")
	d, diags := ParseFile(missing, KindResource, "ko")
	if d.Path != missing || d.Kind != KindResource || d.Source != nil || d.AST != nil {
		t.Errorf("unreadable document = %+v", d)
	}
	if len(diags) != 1 || diags[0].Code != CodeRead || diags[0].Pos != (diagnostic.Pos{File: missing}) || diags[0].Phase != diagnostic.PhaseParse || diags[0].Level != diagnostic.LevelCheck || diags[0].Message == "" {
		t.Errorf("unreadable diags = %+v", diags)
	}
	path := filepath.Join(dir, "things.md")
	infraWrite(t, path, infraThings("- `읽기 권한` 의 경우에\n  1. `관리자` 는 일반 규칙이다\n"))
	d, diags = ParseFile(path, KindResource, "ko")
	if len(diags) != 0 || d.AST == nil || d.AST.Subject != "things" || d.AST.SubjectSpan.Line != 4 {
		t.Errorf("parsed = %+v, %v", d, diags)
	}
}
