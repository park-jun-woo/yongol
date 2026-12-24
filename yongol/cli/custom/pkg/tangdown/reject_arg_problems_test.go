//ff:func feature=tangdown type=test control=sequence
//ff:what rejectArgProblems — 둘 다 없으면 둘, 정수·문자열이면 없음, 맥락 값은 통과
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestRejectArgProblems(t *testing.T) {
	if got := rejectArgProblems(ast.Exec{Line: 3}); len(got) != 2 || got[0].At.Line != 3 {
		t.Errorf("empty = %+v", got)
	}
	ok := ast.Exec{Args: []ast.DoArg{{Name: "code", Kind: ast.NumberArg, Value: "404"}, {Name: "message", Kind: ast.StringArg, Value: "x"}}}
	ctx := ast.Exec{Args: []ast.DoArg{{Name: "code", Kind: ast.CtxArg, Value: "request"}, {Name: "message", Kind: ast.CtxArg, Value: "request"}}}
	if got := append(rejectArgProblems(ok), rejectArgProblems(ctx)...); len(got) != 0 {
		t.Errorf("good = %+v", got)
	}
}
