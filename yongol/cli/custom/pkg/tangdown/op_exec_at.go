//ff:func feature=tangdown type=util control=sequence
//ff:what OpExec.At — 문장 안 자리(인자 이름 등)의 원문 위치. 자리가 기록되지 않았으면 문장의 처음
package tangdown

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// At returns the source range of s, a span inside the statement of e, or
// of the statement itself when s is not recorded.
func (e OpExec) At(s ast.Span) (pos, end diagnostic.Pos) {
	if s.Line == 0 {
		s = stmtSpan(e.Exec.Line, e.Exec.Col, e.Exec.EndLine, e.Exec.EndCol)
	}
	return e.Doc.at(s)
}
