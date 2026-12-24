//ff:func feature=tangdown type=test control=sequence
//ff:what caseNode — 사안 안 이름으로 노드를 찾고 없으면 false인지 본다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCaseNode(t *testing.T) {
	c := &ast.Case{Nodes: []ast.Node{{Name: "주인"}, {Name: "관리자"}}}
	if n, ok := caseNode(c, "관리자"); !ok || n != &c.Nodes[1] {
		t.Errorf("관리자: got %v %v", n, ok)
	}
	if n, ok := caseNode(c, "없음"); ok || n != nil {
		t.Errorf("없음: got %v %v", n, ok)
	}
}
