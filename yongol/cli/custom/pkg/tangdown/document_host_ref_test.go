//ff:func feature=tangdown type=test control=sequence
//ff:what Document.hostRef — 별칭의 참조 경로·종류·위치를 붙이고 없는 별칭은 경로를 비우는지 본다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestDocumentHostRef(t *testing.T) {
	d := &Document{
		Path:   "services/x.md",
		Source: []byte("# x\n  - line\n"),
		AST:    &ast.Document{Subject: "X", Sees: []ast.See{{Alias: "외부", Package: "pkg/ext"}}},
	}
	got := d.hostRef(ast.Ref{Alias: "외부", Name: "Fetch"}, HostDo, 2)
	want := HostRef{Doc: "X", Alias: "외부", Package: "pkg/ext", Name: "Fetch", Kind: HostDo,
		Pos: diagnostic.Pos{File: "services/x.md", Line: 2, Col: 3}}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if got := d.hostRef(ast.Ref{Alias: "없음", Name: "F"}, HostRule, 1); got.Package != "" || got.Kind != HostRule {
		t.Errorf("undeclared alias: got %+v", got)
	}
}
