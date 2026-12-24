//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGV-042 — 자원 문서의 전이 사안 집합과 features tables.<t>.states 간선 집합이 같아야 한다(양방향)
package tangdown

import (
	"maps"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// stateEdgeDiags matches the transition cases of the resource documents
// of s with the features states of f (YGV-042, legacy XFS-01 and XMS-25):
// every transition is an edge between declared states of its table
// (transitionEdgeProblem, at the case), every features edge has its
// transition case (missingTransitionDiags, at the state in the catalog).
func (s *Set) stateEdgeDiags(f *features.Document) []diagnostic.Diagnostic {
	have := map[string]bool{}
	var out []diagnostic.Diagnostic
	for _, t := range s.Transitions() {
		have[t.Table+"\x00"+t.From+arrow+t.To] = true
		if msg := transitionEdgeProblem(t, stateNames(f.Tables[t.Table].States)); msg != "" {
			out = append(out, validateDiag(t.Pos, CodeStateEdges, msg, "Make features tables."+t.Table+".states and the transition cases of services/"+t.Table+".md one set of edges"))
		}
	}
	for _, key := range slices.Sorted(maps.Keys(f.Tables)) {
		out = append(out, missingTransitionDiags(f, key, have)...)
	}
	return out
}
