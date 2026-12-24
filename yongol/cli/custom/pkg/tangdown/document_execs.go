//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what Document.execs — 업무·내부 본문의 do 문장 전부(업무 먼저, 소스 순서)
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// execs returns every do statement of d: the endpoint bodies, then the
// internal bodies, each in source order. Cases only judge (tangdown rejects
// an execution inside a case), so these are all the do statements.
func (d *Document) execs() []ast.Exec {
	var out []ast.Exec
	for _, ep := range d.AST.Provides {
		out = append(out, ep.Execs...)
	}
	for _, in := range d.AST.Internals {
		out = append(out, in.Execs...)
	}
	return out
}
