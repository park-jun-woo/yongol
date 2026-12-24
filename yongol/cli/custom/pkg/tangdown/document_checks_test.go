//ff:func feature=tangdown type=test control=sequence
//ff:what Document.checks — 자원 문서는 nil, 흐름 문서는 다른 문서 판정 노드와 do 조건 `별칭`.`사안`만 표·전이 상태와 함께 뽑는다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentChecks(t *testing.T) {
	res := bindDoc(KindResource, "things")
	res.AST.Cases = []ast.Case{{Name: "c", Nodes: []ast.Node{{Name: "n", Checking: &ast.Ref{Alias: "자원", Name: "편집 권한"}}}}}
	owners := map[string]string{caseKey(".", "편집 권한"): "things", caseKey(".", "draft → sent"): "things"}
	if got := res.checks(owners); got != nil {
		t.Errorf("resource checks: %+v", got)
	}
	d := bindDoc(KindFlow, "op")
	d.AST.Cases = []ast.Case{
		{Name: "c", Nodes: []ast.Node{
			{Name: "plain"},
			{Name: "local", Checking: &ast.Ref{Name: "x"}},
			{Name: "perm", Checking: &ast.Ref{Alias: "자원", Name: "편집 권한"}, Line: 2},
		}},
		{Name: "d", Nodes: []ast.Node{
			{Name: "move", Checking: &ast.Ref{Alias: "외부", Name: "a → b"}, Line: 3},
			{Name: "gone", Checking: &ast.Ref{Alias: "자원", Name: "없는 사안"}, Line: 4},
		}},
	}
	d.AST.Provides = []ast.Endpoint{{Name: "op", Execs: []ast.Exec{
		{Kind: ast.DoExec, Node: "c", Line: 5},
		{Kind: ast.DoExec, Node: "draft → sent", NodeAlias: "자원", Unless: true, Line: 1},
	}}}
	got := d.checks(owners)
	if len(got) != 4 {
		t.Fatalf("checks: %+v", got)
	}
	want0 := CheckRef{Op: "op", Case: "c", Node: "perm", Alias: "자원", Table: "things", Target: "편집 권한", Pos: d.pos(2)}
	if got[0] != want0 {
		t.Errorf("first = %+v, want %+v", got[0], want0)
	}
	want1 := CheckRef{Op: "op", Case: "d", Node: "move", Alias: "외부", Target: "a → b", Kind: CaseTransition, From: "a", To: "b", Pos: d.pos(3)}
	if got[1] != want1 {
		t.Errorf("second = %+v, want %+v", got[1], want1)
	}
	if got[2].Table != "" || got[2].Target != "없는 사안" {
		t.Errorf("unowned case = %+v", got[2])
	}
	want3 := CheckRef{Op: "op", Alias: "자원", Table: "things", Target: "draft → sent", Kind: CaseTransition, From: "draft", To: "sent", Pos: d.pos(1)}
	if got[3] != want3 {
		t.Errorf("do condition = %+v, want %+v", got[3], want3)
	}
}
