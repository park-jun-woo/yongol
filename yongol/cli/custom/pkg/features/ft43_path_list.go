//ff:func feature=features type=rule control=iteration dimension=2
//ff:what FTV-031 — op path 목록은 복합 프로젝트에서만, 둘 이상, 문마다 하나까지
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft43PathList finds an op whose path is a list where one string is the
// form (one contract declared, or fewer than two paths), and in a list a
// second path for a door another path already took.
func ft43PathList(doc *Document) []finding {
	var out []finding
	for _, r := range opRefs(doc) {
		rejected := func(repeated bool) bool {
			return featureVerdict(policy.CheckingFTV031, map[string]any{"listed": r.Op.PathList != nil, "mixed": doc.Mode == ModeMixed, "count": len(r.Op.PathList), "repeated": repeated})
		}
		if rejected(false) {
			out = append(out, pathListFinding(doc, r))
			continue
		}
		first := map[Door]string{}
		for _, p := range doc.pathRefs(r.Path, r.Op) {
			if p.Path == "" {
				continue // FTV-008
			}
			taken, repeated := first[p.Door]
			if rejected(repeated) {
				out = append(out, finding{Path: p.Key, Message: fmt.Sprintf("op %q has two %s paths, %q and %q", r.Op.OperationID, p.Door, taken, p.Path), Advice: "Keep one path for each contract; give a second route or command its own op"})
				continue
			}
			first[p.Door] = p.Path
		}
	}
	return out
}
