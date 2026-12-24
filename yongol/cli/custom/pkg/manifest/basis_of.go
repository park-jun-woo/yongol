//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what basisOf — 이긴 반박의 판정 근거: 검토했으나 성립하지 않은 면제와 면제 목록
package manifest

import (
	"github.com/tangine/tangine/go/pkg/tangine"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// basisOf explains why a rebuttal stands: every exemption the graph
// considered for it did not hold, and (for lint) it was not waived.
func basisOf(r rule, trace []tangine.TraceEntry) []string {
	var basis []string
	for _, x := range r.Except {
		if e, ok := traceNode(trace, kindCond, string(x)); ok && !e.Activated {
			basis = append(basis, "except "+string(x)+" does not hold")
		}
	}
	if r.level() == diagnostic.LevelLint {
		basis = append(basis, "not waived")
	}
	return basis
}
