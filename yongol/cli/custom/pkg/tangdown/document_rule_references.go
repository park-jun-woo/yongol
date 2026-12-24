//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what Document.ruleReferences — 규칙 하나의 인자 블록 {…} 맥락 참조와 근거 이름을 모은다
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// ruleReferences collects the context reads of r — one per top-level
// `{…}` argument that is a ctx reference (맥락["a"] or 맥락["a"]["b"]),
// as do statement arguments are read (execReferences) — and its ground
// names, all at the rule's line. A rule has no condition expression any
// more: the host rule function judges, its arguments say what it reads.
func (d *Document) ruleReferences(r ast.InlineRule) []Reference {
	var out []Reference
	for _, a := range r.Args {
		if a.Kind != ast.CtxArg {
			continue
		}
		steps := []string{a.Value}
		if a.Sub != "" {
			steps = append(steps, a.Sub)
		}
		out = append(out, d.reference(steps, "rule", r.Name, orLine(a.ValueSpan, r.Line)))
	}
	for _, g := range r.Grounds {
		out = append(out, d.reference([]string{g}, "ground", r.Name, stmtSpan(r.Line, r.Col, r.EndLine, r.EndCol)))
	}
	return out
}
