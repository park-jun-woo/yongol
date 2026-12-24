//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what Document.transitions — 자원 문서의 전이 사안을 Transition으로 뽑는다(열을 모르면 빈 값)
package tangdown

// transitions returns the transition cases of a resource document in
// order. Column is empty when the case breaks the fixed form (YGV-015).
func (d *Document) transitions() []Transition {
	if d.Kind != KindResource {
		return nil
	}
	rules := ruleIndex(d.AST)
	var out []Transition
	for _, c := range d.AST.Cases {
		from, to, ok := transitionName(c.Name)
		if !ok {
			continue
		}
		col, _ := d.fromStateColumn(c, from, rules)
		pos, _ := d.at(orLine(c.NameSpan, c.Line))
		out = append(out, Transition{Table: d.AST.Subject, Column: col, From: from, To: to, Pos: pos})
	}
	return out
}
