//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what Document.references — 문서가 읽는 맥락 경로를 모두 모은다(규칙 인자·근거·필수·do 인자)
package tangdown

// references collects every context path d reads, in section order: rule
// arguments and grounds, case and endpoint requires and do arguments.
func (d *Document) references() []Reference {
	var out []Reference
	for _, r := range d.AST.Rules {
		out = append(out, d.ruleReferences(r)...)
	}
	for _, c := range d.AST.Cases {
		for _, q := range c.Requires {
			out = append(out, d.reference([]string{q.Field}, "requires", c.Name, orLine(q.FieldSpan, q.Line)))
		}
	}
	for _, ep := range d.AST.Provides {
		for _, q := range ep.Requires {
			out = append(out, d.reference([]string{q.Field}, "requires", ep.Name, orLine(q.FieldSpan, q.Line)))
		}
	}
	return append(out, d.execReferences()...)
}
