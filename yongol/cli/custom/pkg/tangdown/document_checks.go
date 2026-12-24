//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what Document.checks — 흐름 문서가 다른 문서 사안을 쓰는 자리(다른 문서 판정 노드, do 조건 `별칭`.`사안`)를 CheckRef로 뽑는다
package tangdown

// checks returns every use of another document's case in a flow document:
// first the alias-qualified checking nodes in case order, then the do
// conditions `별칭`.`사안` in body order (checkRef). Resource documents
// give nil.
func (d *Document) checks(owners map[string]string) []CheckRef {
	if d.Kind != KindFlow {
		return nil
	}
	var out []CheckRef
	for _, c := range d.AST.Cases {
		for _, n := range c.Nodes {
			if _, cross := d.checkedKind(n); cross {
				out = append(out, d.checkRef(c.Name, n.Name, n.Checking.Alias, n.Checking.Name, orLine(n.Checking.Span, n.Line), owners))
			}
		}
	}
	for _, e := range d.execs() {
		if e.NodeAlias != "" {
			out = append(out, d.checkRef("", "", e.NodeAlias, e.Node, orLine(e.CondSpan, e.Line), owners))
		}
	}
	return out
}
