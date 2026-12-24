//ff:func feature=features type=rule control=iteration dimension=1
//ff:what FTV-026 — 구독 처리기 handle이 op 이름이나 다른 handle과 같으면 check(엔드포인트 이름은 op와 함께 전역 유일)
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft38HandleUnique finds a topic handle already used as an op or as
// another handle, in any feature: handles and ops share one endpoint name
// space (TANGDOWN documents, generated Go methods).
func ft38HandleUnique(doc *Document) []finding {
	seen := map[string]string{} // name → key path of its first use
	declared := keyPresent(seen)
	for _, r := range opRefs(doc) {
		if !declared(r.Op.OperationID) {
			seen[r.Op.OperationID] = r.Path + ".op"
		}
	}
	var out []finding
	for _, r := range topicRefs(doc) {
		h, at := r.Topic.Handle, r.Path+".handle"
		if featureVerdict(policy.CheckingFTV026, map[string]any{"seen": declared(h), "handle": h}) {
			first := seen[h]
			out = append(out, finding{Path: at, Message: fmt.Sprintf("handle %q is already used (first at %s)", h, posRef(doc.Source.At(first), doc.Source.At(at))), Advice: "Give every handler a name no op or other handler has"})
			continue
		}
		seen[h] = at
	}
	return out
}
