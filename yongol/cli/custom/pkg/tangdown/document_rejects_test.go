//go:build ignore

// 지울 파일: 새 TANGDOWN 구조(사안은 판정만, do 인자·출력은 do 문장, 거절은 error.Response)에서 쓰지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=test control=sequence
//ff:what Document.rejects — do 거절 간선만 노드별로 모으고 undo·함수 없음·다른 패키지는 뺀다
package tangdown

import (
	"slices"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentRejects(t *testing.T) {
	d := bindDoc(KindFlow, "op")
	c := ast.Case{Name: "a", Execs: []ast.Exec{
		{Kind: ast.UndoExec, Func: &ast.Ref{Alias: "거절", Name: "Gone"}, Node: "m"},
		{Kind: ast.DoExec, Node: "m"},
		{Kind: ast.DoExec, Func: &ast.Ref{Alias: "모델", Name: "CreateX"}, Node: "m"},
		{Kind: ast.DoExec, Func: &ast.Ref{Alias: "거절", Name: "Forbidden"}, Node: "n"},
		{Kind: ast.DoExec, Func: &ast.Ref{Alias: "거절", Name: "Conflict"}, Node: "n"},
	}}
	got := d.rejects(c)
	if len(got) != 1 || !slices.Equal(got["n"], []string{"Forbidden", "Conflict"}) {
		t.Errorf("rejects = %v", got)
	}
}
