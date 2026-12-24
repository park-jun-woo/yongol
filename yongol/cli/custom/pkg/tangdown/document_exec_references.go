//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what Document.execReferences — do 문장 인자 가운데 맥락 참조(맥락["a"]["b"])를 Reference로 만든다
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// execReferences returns the context reads of every do statement of d:
// one reference per ctx argument (one or two steps), owned by the called
// function, at the statement's line. Literal arguments are not reads.
func (d *Document) execReferences() []Reference {
	var out []Reference
	for _, e := range d.execs() {
		for _, a := range e.Args {
			if a.Kind != ast.CtxArg {
				continue
			}
			steps := []string{a.Value}
			if a.Sub != "" {
				steps = append(steps, a.Sub)
			}
			out = append(out, d.reference(steps, "argument", execOwner(e), orLine(a.ValueSpan, e.Line)))
		}
	}
	return out
}
