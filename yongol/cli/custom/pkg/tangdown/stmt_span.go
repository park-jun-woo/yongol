//ff:func feature=tangdown type=util control=sequence
//ff:what stmtSpan — 문장의 시작 줄·열과 끝 줄·열(tangdown AST 문장 필드)을 ast.Span으로 묶는다
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// stmtSpan is the span of a statement from its tangdown AST position fields:
// Line and Col where it starts, EndLine and EndCol where it ends.
func stmtSpan(line, col, endLine, endCol int) ast.Span {
	return ast.Span{Line: line, Col: col, EndLine: endLine, EndCol: endCol}
}
