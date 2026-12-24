//ff:func feature=tangdown type=util control=selection
//ff:what Document.endpointSpan — 문서 첫 업무 이름의 위치(업무가 없으면 주제 줄)
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// endpointSpan is where the first endpoint of d is named, or its subject
// statement when it has none.
func (d *Document) endpointSpan() ast.Span {
	switch {
	case len(d.AST.Provides) == 0:
		return d.AST.SubjectSpan
	default:
		return orLine(d.AST.Provides[0].NameSpan, d.AST.Provides[0].Line)
	}
}
