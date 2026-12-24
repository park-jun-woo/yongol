//go:build ignore

// 지울 파일: tangdown가 조건식 규칙 문법(비교·논리·경로·한정사·값 호출)을 걷어내 조건식이 없다(2026-12-05, tangdown 1f9ccca). 규칙의 원자 판정은 호스트 규칙 함수가 한다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=test control=sequence
//ff:what Document.condHostRefs — 조건식의 술어 호출은 rule, 피연산자 호출은 value로 규칙 줄에 모으는지 본다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentCondHostRefs(t *testing.T) {
	d := &Document{AST: &ast.Document{Sees: []ast.See{{Alias: "외부", Package: "pkg/ext"}}}}
	if got := d.condHostRefs(nil, 3); len(got) != 0 {
		t.Errorf("nil cond: got %+v", got)
	}
	cond := ast.Logic{Op: "and", Terms: []ast.Expr{
		ast.Call{Fn: ast.Ref{Alias: "외부", Name: "Ok"}},
		ast.Compare{Lhs: ast.Call{Fn: ast.Ref{Alias: "외부", Name: "Count"}}, Op: ">", Rhs: ast.Path{Steps: []string{"me", "n"}}},
	}}
	got := d.condHostRefs(cond, 7)
	if len(got) != 2 {
		t.Fatalf("got %d refs %+v, want 2", len(got), got)
	}
	if got[0].Name != "Ok" || got[0].Kind != HostRule || got[0].Pos.Line != 7 {
		t.Errorf("predicate call: got %+v", got[0])
	}
	if got[1].Name != "Count" || got[1].Kind != HostValue || got[1].Package != "pkg/ext" {
		t.Errorf("value call: got %+v", got[1])
	}
}
