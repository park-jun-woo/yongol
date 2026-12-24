//ff:func feature=tangdown type=test control=sequence
//ff:what Document.transitions — 흐름 문서는 nil, 자원 문서는 전이 사안만 열(모르면 빈 값)과 함께 뽑는다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentTransitions(t *testing.T) {
	flow := bindDoc(KindFlow, "op")
	flow.AST.Cases = []ast.Case{{Name: "a → b"}}
	if got := flow.transitions(); got != nil {
		t.Errorf("flow transitions: %+v", got)
	}
	d := bindDoc(KindResource, "orders")
	d.AST.Sees = append(d.AST.Sees, ast.See{Alias: "식", Package: pathExpression})
	d.AST.Rules = []ast.InlineRule{{Name: "isDraft", Using: &ast.Ref{Alias: "식", Name: "Equals"}, Args: []ast.DoArg{
		{Name: "value", Kind: ast.CtxArg, Value: "orders", Sub: "status"},
		{Name: "target", Kind: ast.StringArg, Value: "draft"},
	}}}
	d.AST.Cases = []ast.Case{
		{Name: "편집 권한", Line: 1},
		{Name: "draft → sent", Nodes: []ast.Node{{Name: "isDraft"}}, Line: 2},
		{Name: "sent → done", Nodes: []ast.Node{{Name: "isSent"}}, Line: 3},
	}
	got := d.transitions()
	if len(got) != 2 {
		t.Fatalf("transitions: %+v", got)
	}
	if got[0].Table != "orders" || got[0].Column != "status" || got[0].From != "draft" || got[0].To != "sent" || got[0].Pos.Line != 2 {
		t.Errorf("first: %+v", got[0])
	}
	if got[1].Column != "" || got[1].From != "sent" || got[1].To != "done" {
		t.Errorf("second: %+v", got[1])
	}
}
