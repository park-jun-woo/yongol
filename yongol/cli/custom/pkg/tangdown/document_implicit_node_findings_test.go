//ff:func feature=tangdown type=test control=sequence
//ff:what Document.implicitNodeFindings — using·판정·규칙 선언이 없는 노드만 찾는다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentImplicitNodeFindings(t *testing.T) {
	d := bindDoc(KindFlow, "op")
	d.AST.Rules = []ast.InlineRule{{Name: "declared"}}
	d.AST.Cases = []ast.Case{
		{Name: "a", Nodes: []ast.Node{
			{Name: "used", Using: &ast.Ref{Alias: "외부", Name: "F"}, Line: 1},
			{Name: "checks", Checking: &ast.Ref{Name: "x"}, Line: 2},
			{Name: "declared", Line: 3},
			{Name: "implicit", Line: 4},
		}},
		{Name: "b", Nodes: []ast.Node{{Name: "again", Line: 5}}},
	}
	expectLines(t, d.implicitNodeFindings(), 4, 5)
}
