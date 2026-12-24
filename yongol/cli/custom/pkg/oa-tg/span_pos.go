//ff:func feature=oatg type=util control=sequence
//ff:what spanPos — TANGDOWN 문서에서 구간이 시작하는 위치(구간 줄이 없으면 문 줄·열)
package oatg

import (
	"github.com/tangine/tangcore/go/pkg/ast"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// spanPos is where s starts in the document at path, columns in bytes;
// when s is not recorded (no line), the statement e starts there instead.
func spanPos(path string, s ast.Span, e ast.Exec) diagnostic.Pos {
	if s.Line == 0 {
		return diagnostic.Pos{File: path, Line: e.Line, Col: e.Col}
	}
	return diagnostic.Pos{File: path, Line: s.Line, Col: s.Col}
}
