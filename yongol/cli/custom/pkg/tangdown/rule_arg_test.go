//ff:func feature=tangdown type=test control=sequence
//ff:what ruleArg — 이름이 같은 최상위 인자를 찾고 없으면 false
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestRuleArg(t *testing.T) {
	args := []ast.DoArg{{Name: "value", Kind: ast.CtxArg, Value: "users"}, {Name: "target", Kind: ast.NumberArg, Value: "0"}}
	if a, ok := ruleArg(args, "target"); !ok || a.Value != "0" {
		t.Errorf("target: %+v %v", a, ok)
	}
	if a, ok := ruleArg(args, "list"); ok || a.Name != "" {
		t.Errorf("list: %+v %v", a, ok)
	}
}
