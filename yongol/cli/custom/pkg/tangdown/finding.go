//ff:type feature=tangdown type=model
//ff:what finding — 검출기가 찾은 위반 하나(원문 범위, 무엇이 틀렸나, 어떻게 고치나)
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// finding is one violation found by a detector: the source range it
// concerns (tangdown's ast.Span of the offending part, or else of the
// statement; the zero Span is the whole file), what is wrong and how to
// fix it.
type finding struct {
	At      ast.Span
	Message string
	Advice  string
}
