//ff:func feature=tgmo type=util control=sequence
//ff:what spanPos — 문서 범위의 시작 위치, 범위를 모르면 대신 줄·열
package tgmo

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// spanPos returns where sp starts in the document at path, or line and
// col when tangdown gave no span.
func spanPos(path string, sp ast.Span, line, col int) diagnostic.Pos {
	if sp.Line == 0 {
		return diagnostic.Pos{File: path, Line: line, Col: col}
	}
	return diagnostic.Pos{File: path, Line: sp.Line, Col: sp.Col}
}
