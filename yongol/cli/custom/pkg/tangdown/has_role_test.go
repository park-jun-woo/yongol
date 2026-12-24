//ff:func feature=tangdown type=test control=sequence
//ff:what hasRole — 사안에 그 역할의 노드가 있을 때만 참인지 본다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestHasRole(t *testing.T) {
	c := ast.Case{Nodes: []ast.Node{{Name: "a", Role: ast.GeneralRule}, {Name: "b", Role: ast.CounterRule}}}
	if !hasRole(c, ast.CounterRule) {
		t.Error("counter rule should be found")
	}
	if hasRole(c, ast.ExceptRule) {
		t.Error("except rule should not be found")
	}
}
