//ff:func feature=features type=rule control=iteration dimension=2
//ff:what FTV-002 — 같은 메서드·경로(경로 변수 이름 무시)를 두 op가 쓰면 check
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft02DuplicateRoute finds two ops on the same HTTP route. Path variable
// names do not make routes different: "GET /posts/{id}" and
// "GET /posts/{postId}" collide in the router. Paths FTV-004 rejects are
// skipped, and so are the command lines of the cli door.
func ft02DuplicateRoute(doc *Document) []finding {
	var out []finding
	seen := map[string]string{} // route key → op that took it first
	declared := keyPresent(seen)
	for _, r := range opRefs(doc) {
		for _, p := range doc.pathRefs(r.Path, r.Op) {
			method, route, _ := SplitPath(p.Path)
			key := routeKey(method, route)
			routed := p.Door == DoorHTTP
			invalid := pathCase(p.Path, !routed)
			if featureVerdict(policy.CheckingFTV002, map[string]any{
				"seen":      declared(key),
				"openCLI":   !routed,
				"path":      p.Path,
				"pathIssue": invalid,
			}) {
				first := seen[key]
				out = append(out, finding{Path: p.Key, Message: fmt.Sprintf("route %q is also used by op %q", p.Path, first), Advice: "Give each op its own method and route"})
				continue
			}
			if !invalid {
				seen[key] = r.Op.OperationID
			}
		}
	}
	return out
}
