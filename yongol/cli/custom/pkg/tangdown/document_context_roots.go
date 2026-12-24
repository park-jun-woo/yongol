//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what Document.contextRoots — 흐름 문서에서 알려진 맥락 루트(current-claim, request·query·client·message, do 출력 키)
package tangdown

// contextRoots returns the roots a flow document may read (GRAMMAR.md):
// current-claim; request, query, client and message when it has an
// endpoint (which of them an op or a handler endpoint reads is checked
// against the features catalog, YGV-036); and the top-level keys its do
// statements write (outputs of earlier steps).
func (d *Document) contextRoots() map[string]bool {
	roots := map[string]bool{rootClaim: true}
	if len(d.AST.Provides) > 0 {
		roots[rootRequest], roots[rootQuery], roots[rootClient], roots[rootMessage] = true, true, true, true
	}
	// All and Any bind an item for the case being evaluated, as Each does for a step.
	for _, c := range d.AST.Cases {
		for _, n := range c.Nodes {
			if q := n.Quantifier; q != nil {
				roots[q.Item] = true
			}
		}
	}
	for _, e := range d.execs() {
		for _, loop := range e.Each {
			roots[loop.Item] = true
		}
		for _, o := range e.Outputs {
			roots[o.Key] = true
		}
	}
	return roots
}
