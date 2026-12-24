//ff:func feature=tangdown type=test control=sequence
//ff:what execOwner — 함수 없는 문장은 "", 있으면 "별칭.함수"
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestExecOwner(t *testing.T) {
	if got := execOwner(ast.Exec{}); got != "" {
		t.Errorf("no function: %q", got)
	}
	if got := execOwner(ast.Exec{Func: &ast.Ref{Alias: "error", Name: "Response"}}); got != "error.Response" {
		t.Errorf("function: %q", got)
	}
}
