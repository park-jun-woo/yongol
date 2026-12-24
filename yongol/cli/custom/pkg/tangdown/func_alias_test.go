//ff:func feature=tangdown type=test control=sequence
//ff:what funcAlias — 함수 없는 문장은 "", 있으면 그 별칭(별칭 없는 이름이면 "")
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestFuncAlias(t *testing.T) {
	if got := funcAlias(ast.Exec{}); got != "" {
		t.Errorf("no function: %q", got)
	}
	if got := funcAlias(ast.Exec{Func: &ast.Ref{Alias: "결제", Name: "Charge"}}); got != "결제" {
		t.Errorf("qualified: %q", got)
	}
	if got := funcAlias(ast.Exec{Func: &ast.Ref{Name: "Local"}}); got != "" {
		t.Errorf("unqualified: %q", got)
	}
}
