//ff:func feature=tangdown type=test control=sequence
//ff:what Document.contextRoots — current-claim, 업무면 request·query·client·message(내부 줄만 있으면 없음), do 출력 키를 루트로 주는지 본다
package tangdown

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentContextRoots(t *testing.T) {
	bare := &Document{Kind: KindFlow, AST: &ast.Document{}}
	if got := bare.contextRoots(); !reflect.DeepEqual(got, map[string]bool{rootClaim: true}) {
		t.Errorf("bare: got %v", got)
	}
	d := &Document{Kind: KindFlow, AST: &ast.Document{
		Provides: []ast.Endpoint{{Name: "Do", Execs: []ast.Exec{
			{Kind: ast.DoExec, Func: &ast.Ref{Alias: "모델", Name: "Find"}, Outputs: []ast.DoOutput{{Key: "workflows", Name: "result"}}},
			{Kind: ast.DoExec, Func: &ast.Ref{Alias: "모델", Name: "Touch"}, Each: []ast.Iteration{{List: "rows", Item: "row"}}},
		}}},
		Internals: []ast.Internal{{Kind: ast.OnEvent, Event: "start", Execs: []ast.Exec{
			{Kind: ast.DoExec, Func: &ast.Ref{Alias: "모델", Name: "Load"}, Outputs: []ast.DoOutput{{Key: "items", Sub: "first", Name: "result"}}},
		}}},
	}}
	want := map[string]bool{rootClaim: true, rootRequest: true, rootQuery: true, rootClient: true, rootMessage: true, "row": true, "workflows": true, "items": true}
	if got := d.contextRoots(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if !d.readKeys()["rows"] {
		t.Error("Each source not read")
	}
	d.AST.Provides = nil
	want = map[string]bool{rootClaim: true, "items": true}
	if got := d.contextRoots(); !reflect.DeepEqual(got, want) {
		t.Errorf("internal only: got %v, want %v", got, want)
	}
}
