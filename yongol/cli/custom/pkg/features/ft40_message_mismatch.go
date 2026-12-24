//ff:func feature=features type=rule control=iteration dimension=2
//ff:what FTV-028 — 같은 토픽의 발행 message와 구독 message가 필드나 타입이 다르면 check
package features

import (
	"fmt"
	"maps"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft40MessageMismatch finds a publish whose message differs, in its
// fields or their types, from the message of a subscription to the same
// topic: the handler would read fields the publisher does not send.
func ft40MessageMismatch(doc *Document) []finding {
	var out []finding
	for _, p := range publishRefs(doc) {
		for _, t := range topicRefs(doc) {
			if !featureVerdict(policy.CheckingFTV028, map[string]any{
				"published":   p.Publish.Topic,
				"subscribed":  t.Topic.Topic,
				"equalSchema": maps.Equal(p.Publish.Message, t.Topic.Message),
			}) {
				continue
			}
			out = append(out, finding{Path: p.Path + ".message", Message: fmt.Sprintf("op %q publishes %q with message %s, but handle %q subscribes with %s", p.Op, p.Publish.Topic, messageText(p.Publish.Message), t.Topic.Handle, messageText(t.Topic.Message)), Advice: "Write the same fields and types on both sides of the topic"})
		}
	}
	return out
}
