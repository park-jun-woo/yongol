//ff:func feature=tangdown type=test control=sequence
//ff:what Document.fromStateColumn — 일반 노드가 하나이고 그 규칙이 from 상태 꼴 호스트 규칙일 때만 열을 준다(예외·반박 노드는 상관없다)
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentFromStateColumn(t *testing.T) {
	d := bindDoc(KindResource, "orders")
	d.AST.Sees = append(d.AST.Sees, ast.See{Alias: "상태", Package: pathState})
	isFrom := ast.InlineRule{Name: "alone", Using: &ast.Ref{Alias: "상태", Name: "IsCurrentState"}, Args: []ast.DoArg{
		{Name: "from", Kind: ast.StringArg, Value: "draft"},
		{Name: "current-state", Kind: ast.CtxArg, Value: "orders", Sub: "status"},
	}}
	rules := map[string]*ast.InlineRule{
		"alone": &isFrom,
		"other": {Name: "other", Using: &ast.Ref{Alias: "외부", Name: "F"}},
	}
	check := func(nodes []ast.Node, want string, wantOK bool) {
		t.Helper()
		col, ok := d.fromStateColumn(ast.Case{Name: "draft → sent", Nodes: nodes}, "draft", rules)
		if col != want || ok != wantOK {
			t.Errorf("fromStateColumn(%+v) = %q, %v; want %q, %v", nodes, col, ok, want, wantOK)
		}
	}
	deny := ast.Node{Name: "deny", Role: ast.ExceptRule}
	check([]ast.Node{deny}, "", false)
	check([]ast.Node{{Name: "alone"}, {Name: "other"}}, "", false)
	check([]ast.Node{{Name: "alone", Using: &ast.Ref{Name: "f"}}}, "", false)
	check([]ast.Node{{Name: "alone", Checking: &ast.Ref{Name: "c"}}}, "", false)
	check([]ast.Node{{Name: "missing"}}, "", false)
	check([]ast.Node{{Name: "other"}}, "", false)
	check([]ast.Node{{Name: "alone"}, deny}, "status", true)
}
