//ff:func feature=tgmo type=test control=sequence
//ff:what funcName — 별칭.이름
package tgmo

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestFuncName(t *testing.T) {
	if got := funcName(ast.Exec{Func: &ast.Ref{Alias: "모델", Name: "Q"}}); got != "모델.Q" {
		t.Fatalf("name: %s", got)
	}
}
