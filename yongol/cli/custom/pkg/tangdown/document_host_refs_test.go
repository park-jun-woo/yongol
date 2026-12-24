//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what Document.hostRefs — 규칙 선언·사안 노드 함수·업무와 내부의 do를 원문 차례로 모으고 함수 없는 규칙·실행은 빼는지 본다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentHostRefs(t *testing.T) {
	d := &Document{AST: &ast.Document{
		Sees: []ast.See{{Alias: "외부", Package: "pkg/ext"}},
		Rules: []ast.InlineRule{
			{Name: "선언", Using: &ast.Ref{Alias: "외부", Name: "Decl"}, Line: 15},
			{Name: "함수 없음", Line: 16},
		},
		Cases: []ast.Case{{Name: "사안", Nodes: []ast.Node{{Name: "n", Using: &ast.Ref{Alias: "외부", Name: "Node"}, Line: 19}}}},
		Provides: []ast.Endpoint{{Name: "Op", Execs: []ast.Exec{
			{Kind: ast.DoExec, Func: &ast.Ref{Alias: "외부", Name: "Do"}, Line: 22},
			{Kind: ast.RunExec, Case: "사안", Line: 23},
		}}},
		Internals: []ast.Internal{{Kind: ast.OnEvent, Event: "e", Execs: []ast.Exec{{Kind: ast.DoExec, Func: &ast.Ref{Alias: "외부", Name: "Send"}, Line: 26}}}},
	}}
	names := ""
	for _, r := range d.hostRefs() {
		names += r.Name + ":" + string(r.Kind) + ":" + r.Package + " "
	}
	want := "Decl:rule:pkg/ext Node:rule:pkg/ext Do:do:pkg/ext Send:do:pkg/ext "
	if names != want {
		t.Errorf("got %q, want %q", names, want)
	}
}
