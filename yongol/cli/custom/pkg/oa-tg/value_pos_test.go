//ff:func feature=oatg type=test control=sequence
//ff:what valuePos — 값 구간이 있으면 그 위치, 없으면 응답 함수 위치
package oatg

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestValuePos(t *testing.T) {
	a := answer{Pos: diagnostic.Pos{File: "f.md", Line: 3, Col: 9}}
	if got := valuePos(a, ast.DoArg{ValueSpan: ast.Span{Line: 3, Col: 5}}); got != (diagnostic.Pos{File: "f.md", Line: 3, Col: 5}) {
		t.Errorf("%+v", got)
	}
	if got := valuePos(a, ast.DoArg{}); got != a.Pos {
		t.Errorf("%+v", got)
	}
}
