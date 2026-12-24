//ff:func feature=tangdown type=test control=sequence
//ff:what Document.checkingProblem — 문서 종류·별칭·역할·관문 사안 종류·거절 쓰임을 차례로 보고 일반 공유 판정 관문(이름이 "… 권한"이어도)은 아무 상태로 거절해도 된다
package tangdown

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentCheckingProblem(t *testing.T) {
	gate := ast.Node{Name: "g", Role: ast.GeneralRule, Checking: &ast.Ref{Alias: "자원", Name: "a → b"}}
	c := ast.Case{Name: "a", Nodes: []ast.Node{gate}}
	check := func(d *Document, c ast.Case, n ast.Node, kind CaseKind, want string) {
		t.Helper()
		got := d.checkingProblem(c, n, kind)
		if (want == "") != (got == "") || !strings.Contains(got, want) {
			t.Errorf("checkingProblem = %q, want %q", got, want)
		}
	}
	flow := bindDoc(KindFlow, "op")
	flow.AST.Provides = []ast.Endpoint{{Name: "op", Execs: []ast.Exec{
		{Kind: ast.DoExec, Node: "a", Unless: true, Func: &ast.Ref{Alias: "error", Name: rejectFunc}, Args: []ast.DoArg{{Name: rejectCode, Kind: ast.NumberArg, Value: "409"}}},
	}}}
	check(bindDoc(KindResource, "things"), c, gate, CaseTransition, "only a flow document")
	bad := gate
	bad.Checking = &ast.Ref{Alias: "외부", Name: "a → b"}
	check(flow, c, bad, CaseTransition, "is not the resource documents' package")
	shared := ast.Node{Name: "s", Role: ast.GeneralRule, Checking: &ast.Ref{Alias: "자원", Name: "편집 권한"}}
	check(flow, ast.Case{Name: "a", Nodes: []ast.Node{shared}}, shared, "", "")
	check(flow, ast.Case{Name: "a", Nodes: []ast.Node{gate, shared}}, shared, "", "mixes it with other general rules")
	except := gate
	except.Role = ast.ExceptRule
	check(flow, c, except, CaseTransition, "is a general rule of its gate case")
	mixed := ast.Case{Name: "a", Nodes: []ast.Node{gate, {Name: "plain", Role: ast.GeneralRule}}}
	check(flow, mixed, gate, CaseTransition, "mixes it with other general rules")
	check(flow, c, gate, CaseTransition, "")
	check(flow, ast.Case{Name: "b", Nodes: []ast.Node{gate}}, gate, CaseTransition, "is not the negated condition of a rejection")
}
