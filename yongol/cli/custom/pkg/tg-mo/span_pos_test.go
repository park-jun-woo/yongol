//ff:func feature=tgmo type=test control=sequence
//ff:what spanPos — 범위가 있으면 그 시작, 없으면 주어진 줄·열
package tgmo

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSpanPos(t *testing.T) {
	if got := spanPos("f.md", ast.Span{Line: 3, Col: 9}, 1, 2); got != (diagnostic.Pos{File: "f.md", Line: 3, Col: 9}) {
		t.Errorf("span: %+v", got)
	}
	if got := spanPos("f.md", ast.Span{}, 1, 2); got != (diagnostic.Pos{File: "f.md", Line: 1, Col: 2}) {
		t.Errorf("fallback: %+v", got)
	}
}
