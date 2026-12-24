//ff:func feature=tangdown type=test control=sequence
//ff:what execArg — 이름 붙은 인자를 찾고, 없으면 false
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestExecArg(t *testing.T) {
	e := ast.Exec{Args: []ast.DoArg{{Name: "code", Kind: ast.NumberArg, Value: "404"}}}
	if a, ok := execArg(e, "code"); !ok || a.Value != "404" {
		t.Errorf("code = %+v, %v", a, ok)
	}
	if _, ok := execArg(e, "message"); ok {
		t.Error("message found")
	}
}
