//ff:func feature=oatg type=test control=sequence
//ff:what spanPos — 구간 시작 위치, 구간 줄이 없으면 문 줄·열
package oatg

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSpanPos(t *testing.T) {
	e := ast.Exec{Line: 3, Col: 4}
	if got := spanPos("f.md", ast.Span{Line: 5, Col: 7}, e); got != (diagnostic.Pos{File: "f.md", Line: 5, Col: 7}) {
		t.Fatalf("span: %+v", got)
	}
	if got := spanPos("f.md", ast.Span{}, e); got != (diagnostic.Pos{File: "f.md", Line: 3, Col: 4}) {
		t.Fatalf("exec: %+v", got)
	}
}
