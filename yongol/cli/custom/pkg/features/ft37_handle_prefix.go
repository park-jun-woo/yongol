//ff:func feature=features type=rule control=iteration dimension=1
//ff:what FTV-025 — 구독 처리기 handle이 On + PascalCase가 아니면 check(처리기 문서와 엔드포인트 이름이 op와 구별된다)
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft37HandlePrefix finds a topic handle that is not `On` followed by a
// PascalCase name. The handle names the handler endpoint and its document
// (services/<feature>/<handle>.md); the prefix tells it from an op at a
// glance. An empty handle is FTV-008's.
func ft37HandlePrefix(doc *Document) []finding {
	var out []finding
	for _, r := range topicRefs(doc) {
		h := r.Topic.Handle
		if !featureVerdict(policy.CheckingFTV025, map[string]any{"handle": h}) {
			continue
		}
		out = append(out, finding{Path: r.Path + ".handle", Message: fmt.Sprintf("handle %q must be On followed by a PascalCase name", h), Advice: "Write the handler name like OnWorkflowExecuted"})
	}
	return out
}
