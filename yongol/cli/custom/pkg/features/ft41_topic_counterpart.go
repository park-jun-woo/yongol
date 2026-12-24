//ff:func feature=features type=rule control=iteration dimension=1
//ff:what FTV-029 — 구독자가 없는 발행, 발행자가 없는 구독이면 check(큐는 이 백엔드 안에서만 오간다)
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft41TopicCounterpart finds a published topic no feature subscribes to
// and a subscribed topic no op publishes. The queue the generated backend
// runs carries messages only inside that backend, so either side alone is
// a message nobody reads or a handler that never runs (legacy XSS-57).
func ft41TopicCounterpart(doc *Document) []finding {
	pubs, subs := map[string]bool{}, map[string]bool{}
	for _, p := range publishRefs(doc) {
		pubs[p.Publish.Topic] = true
	}
	for _, t := range topicRefs(doc) {
		subs[t.Topic.Topic] = true
	}
	var out []finding
	for _, p := range publishRefs(doc) {
		if featureVerdict(policy.CheckingFTV029, map[string]any{"topic": p.Publish.Topic, "counterpart": subs[p.Publish.Topic]}) {
			out = append(out, finding{Path: p.Path + ".topic", Message: fmt.Sprintf("op %q publishes %q, which no feature subscribes to", p.Op, p.Publish.Topic), Advice: "Add the topic with its handler under the topics of the feature that reacts to it, or drop the publish"})
		}
	}
	for _, t := range topicRefs(doc) {
		if featureVerdict(policy.CheckingFTV029, map[string]any{"topic": t.Topic.Topic, "counterpart": pubs[t.Topic.Topic]}) {
			out = append(out, finding{Path: t.Path + ".topic", Message: fmt.Sprintf("handle %q subscribes to %q, which no op publishes", t.Topic.Handle, t.Topic.Topic), Advice: "Add the publish to the op that sends the message, or drop the topic"})
		}
	}
	return out
}
