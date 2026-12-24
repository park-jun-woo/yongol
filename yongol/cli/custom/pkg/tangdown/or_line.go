//ff:func feature=tangdown type=util control=selection
//ff:what orLine — 범위가 알려졌으면 그대로, 모르면(줄 0) 줄 line만 가진 범위를 돌려준다
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// orLine returns s when it is known (a line set) and otherwise the span of
// just line: an AST built by a program, or read from a .geul stream,
// carries no spans.
func orLine(s ast.Span, line int) ast.Span {
	switch {
	case s.Line > 0:
		return s
	default:
		return ast.Span{Line: line}
	}
}
