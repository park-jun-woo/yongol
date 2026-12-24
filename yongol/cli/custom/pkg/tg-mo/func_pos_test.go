//ff:func feature=tgmo type=test control=sequence
//ff:what funcPos — 함수 참조 범위, 없으면 문장 시작
package tgmo

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestFuncPos(t *testing.T) {
	e := ast.Exec{Line: 5, Col: 3, Func: &ast.Ref{Span: ast.Span{Line: 5, Col: 30}}}
	if got := funcPos("f.md", e); got.Col != 30 {
		t.Errorf("span: %+v", got)
	}
	e.Func.Span = ast.Span{}
	if got := funcPos("f.md", e); got.Line != 5 || got.Col != 3 {
		t.Errorf("fallback: %+v", got)
	}
}
