//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what Document.gateKind — 일반 규칙이 모두 한 종류(전이·일반 공유 판정)의 다른 문서 판정이면 그 종류와 true, 일반 규칙 없음·전제·종류 섞임이면 false
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentGateKind(t *testing.T) {
	d := bindDoc(KindFlow, "Run")
	check := func(name string) ast.Node {
		return ast.Node{Name: name, Role: ast.GeneralRule, Checking: &ast.Ref{Alias: "자원", Name: name}}
	}
	counter := check("읽기 권한")
	counter.Role = ast.CounterRule
	cases := []struct {
		nodes []ast.Node
		want  CaseKind
		gate  bool
	}{
		{[]ast.Node{counter, check("읽기 권한"), check("쓰기 권한")}, "", true},
		{[]ast.Node{check("draft → active"), check("paused → active")}, CaseTransition, true},
		{[]ast.Node{check("세션 있음"), check("계정 있음")}, "", true},
		{nil, "", false},
		{[]ast.Node{counter}, "", false},
		{[]ast.Node{{Name: "진행", Role: ast.GeneralRule}}, "", false},
		{[]ast.Node{check("읽기 권한"), check("무엇")}, "", true},
		{[]ast.Node{check("draft → active"), check("읽기 권한")}, "", false},
		{[]ast.Node{check("읽기 권한"), check("draft → active")}, "", false},
	}
	for i, c := range cases {
		if got, gate := d.gateKind(ast.Case{Name: "관문", Nodes: c.nodes}); got != c.want || gate != c.gate {
			t.Errorf("case %d: gateKind = %q, %v, want %q, %v", i, got, gate, c.want, c.gate)
		}
	}
}
