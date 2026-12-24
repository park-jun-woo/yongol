//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what graph.addRule — 규칙 하나를 반박 노드로 놓고 불변식·면제·면제 목록 간선을 잇는다
package manifest

import (
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// addRule registers rule r as a counter of the graph's single warrant, gated by
// its exemption conditions and, for a lint rule, by a project waiver.
func (gr *graph) addRule(r rule, claim node) {
	c := gr.g.Counter(refutes).With(node{Kind: kindRule, Name: string(r.ID)}).Level(tangine.Fail)
	ctx := tangine.NewContext()
	ctx.Set("lintRule", r.level() == diagnostic.LevelLint)
	if score, _ := check.CheckingApplywaiver(ctx, nil); score > 0 {
		c.Level(tangine.Review)
		gr.g.Except(waived).With(node{Kind: kindWaiver, Name: string(r.ID)}).Attacks(c)
	}
	c.Attacks(gr.warrant(Invariant(claim.Name), diagnostic.Level(claim.Level)))
	for _, x := range r.Except {
		gr.except(x).Attacks(c)
	}
	gr.counters[r.ID] = c
}
