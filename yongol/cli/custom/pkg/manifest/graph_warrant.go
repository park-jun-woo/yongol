//ff:func feature=manifest type=rule control=sequence
//ff:what graph.warrant — 불변식(수준별) warrant 노드를 한 번만 만든다
package manifest

import (
	"github.com/tangine/tangine/go/pkg/tangine"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// warrant returns the warrant node of invariant inv at level, creating it
// on first use. Check rebuttals and lint rebuttals attack separate
// warrants so a lint finding never brings down the generation claim.
func (gr *graph) warrant(inv Invariant, level diagnostic.Level) *tangine.Rule {
	key := node{Kind: kindInvariant, Name: string(inv), Level: string(level)}
	if w, ok := gr.warrants[key]; ok {
		return w
	}
	w := gr.g.Rule(holds).With(key)
	gr.warrants[key] = w
	return w
}
