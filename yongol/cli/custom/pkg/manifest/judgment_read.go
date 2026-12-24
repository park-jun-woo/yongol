//ff:func feature=manifest type=rule control=selection
//ff:what judgment.read — warrant 하나의 trace에서 불변식 판정과 반박 노드를 읽는다
package manifest

import (
	"github.com/tangine/tangine/go/pkg/tangine"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// read takes one warrant's trace: the warrant entry gives the invariant
// verdict, each counter entry a rebuttal.
func (j *judgment) read(trace []tangine.TraceEntry) {
	for _, e := range trace {
		n := nodeOf(e.Backing)
		switch n.Kind {
		case kindInvariant:
			j.invariants = append(j.invariants, InvariantVerdict{Invariant: Invariant(n.Name), Level: diagnostic.Level(n.Level), Verdict: e.Verdict})
		case kindRule:
			j.rebuttal(j.index[RuleID(n.Name)], e, trace)
		}
	}
}
