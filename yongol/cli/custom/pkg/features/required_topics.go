//ff:func feature=features type=util control=iteration dimension=1
//ff:what requiredTopics — 발행의 topic, 구독의 topic·handle이 비었으면 찾는다
package features

// requiredTopics reports every publish whose topic is empty and every
// topic subscription whose topic or handle is empty.
func requiredTopics(doc *Document) []finding {
	var out []finding
	for _, r := range publishRefs(doc) {
		out = append(out, requiredValues(r.Path, "publish", [2]string{"topic", r.Publish.Topic})...)
	}
	for _, r := range topicRefs(doc) {
		out = append(out, requiredValues(r.Path, "topic", [2]string{"topic", r.Topic.Topic}, [2]string{"handle", r.Topic.Handle})...)
	}
	return out
}
