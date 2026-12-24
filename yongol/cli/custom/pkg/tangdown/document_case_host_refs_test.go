//ff:func feature=tangdown type=test control=sequence
//ff:what Document.caseHostRefs — 사안 노드의 `쓰는` 함수만 rule 참조로 모으고 함수 없는 노드는 빼는지 본다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentCaseHostRefs(t *testing.T) {
	d := &Document{AST: &ast.Document{Subject: "op", Sees: []ast.See{{Alias: "외부", Package: "pkg/ext"}}}}
	if got := d.caseHostRefs(ast.Case{}); got != nil {
		t.Errorf("empty case: %+v", got)
	}
	c := ast.Case{Nodes: []ast.Node{
		{Name: "a", Using: &ast.Ref{Alias: "외부", Name: "Check"}, Line: 20},
		{Name: "b", Line: 21},
	}}
	got := d.caseHostRefs(c)
	if len(got) != 1 || got[0].Name != "Check" || got[0].Kind != HostRule || got[0].Package != "pkg/ext" || got[0].Doc != "op" || got[0].Pos.Line != 20 {
		t.Errorf("got %+v", got)
	}
}
