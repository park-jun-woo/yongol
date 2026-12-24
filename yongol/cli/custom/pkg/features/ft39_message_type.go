//ff:func feature=features type=rule control=iteration dimension=2
//ff:what FTV-027 — 발행·구독 message 필드의 타입이 스칼라 타입이 아니면 check
package features

import (
	"fmt"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft39MessageType finds a publish or topic message field whose type is
// not one of messageTypes.
func ft39MessageType(doc *Document) []finding {
	var paths []string
	msgs := map[string]map[string]string{}
	for _, r := range publishRefs(doc) {
		paths = append(paths, r.Path)
		msgs[r.Path] = r.Publish.Message
	}
	for _, r := range topicRefs(doc) {
		paths = append(paths, r.Path)
		msgs[r.Path] = r.Topic.Message
	}
	var out []finding
	for _, p := range paths {
		for _, field := range sortedKeys(msgs[p]) {
			typ := msgs[p][field]
			if featureVerdict(policy.CheckingFTV027, map[string]any{"type": typ}) {
				out = append(out, finding{Path: p + ".message." + field, Message: fmt.Sprintf("message field %s has type %q, which is not %s", field, typ, strings.Join(messageTypes, ", ")), Advice: "Write one of the scalar types for the field"})
			}
		}
	}
	return out
}
