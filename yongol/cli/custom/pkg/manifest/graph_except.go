//ff:func feature=manifest type=rule control=sequence
//ff:what graph.except — 면제 조건 노드를 한 번만 만든다
package manifest

import "github.com/tangine/tangine/go/pkg/tangine"

// except returns the except node of condition x, creating it on first use.
func (gr *graph) except(x Cond) *tangine.Rule {
	if e, ok := gr.excepts[x]; ok {
		return e
	}
	e := gr.g.Except(exempts).With(node{Kind: kindCond, Name: string(x)})
	gr.excepts[x] = e
	return e
}
