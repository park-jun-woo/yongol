//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what Document.readKeys — 문서가 읽는 맥락 루트 키 전부(규칙·노드 인자와 근거, 필수, do 인자 — 객체·배열 안까지)
package tangdown

// readKeys returns the set of context root keys d reads anywhere: rule
// and case node arguments and grounds, case and endpoint 필수다 lines and
// do arguments, nested object and array values included (argCtxRoots).
func (d *Document) readKeys() map[string]bool {
	out := map[string]bool{}
	add := func(keys []string) {
		for _, k := range keys {
			out[k] = true
		}
	}
	for _, r := range d.AST.Rules {
		add(argCtxRoots(r.Args))
		add(r.Grounds)
	}
	for _, c := range d.AST.Cases {
		for _, q := range c.Requires {
			out[q.Field] = true
		}
		for _, n := range c.Nodes {
			if q := n.Quantifier; q != nil {
				out[q.List] = true
			}
			add(argCtxRoots(n.Args))
			add(n.Grounds)
		}
	}
	for _, ep := range d.AST.Provides {
		for _, q := range ep.Requires {
			out[q.Field] = true
		}
	}
	for _, e := range d.execs() {
		add(argCtxRoots(e.Args))
		for _, loop := range e.Each {
			out[loop.List] = true
		}
	}
	return out
}
