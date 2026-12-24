//go:build ignore

// 지울 파일: 새 TANGDOWN 구조(사안은 판정만, do 인자·출력은 do 문장, 거절은 error.Response)에서 쓰지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=test control=sequence
//ff:what Document.boundExecs — 함수 없는 간선·거절·run은 빼고 do/undo 간선만 사안 순서로 모은다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentBoundExecs(t *testing.T) {
	d := bindDoc(KindFlow, "op")
	d.AST.Cases = []ast.Case{
		{Name: "a", Execs: []ast.Exec{
			{Kind: ast.RunExec, Case: "b", Node: "n", Line: 1},
			{Kind: ast.DoExec, Func: &ast.Ref{Alias: "거절", Name: "Forbidden"}, Node: "n", Line: 2},
			{Kind: ast.DoExec, Func: &ast.Ref{Alias: "모델", Name: "CreateX"}, Node: "n", Line: 3},
			{Kind: ast.RunExec, Func: &ast.Ref{Alias: "외부", Name: "Odd"}, Node: "n", Line: 4},
		}},
		{Name: "b", Execs: []ast.Exec{
			{Kind: ast.UndoExec, Func: &ast.Ref{Alias: "모델", Name: "DeleteX"}, Node: "n", Line: 5},
		}},
	}
	got := d.boundExecs()
	want := []boundExec{{Key: "모델.CreateX", Line: 3}, {Key: "모델.DeleteX", Line: 5}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("boundExecs = %+v, want %+v", got, want)
	}
}
