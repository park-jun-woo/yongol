//ff:type feature=features type=model
//ff:what topicRef — 검사용으로 펼친 구독 토픽 하나(키 경로와 속한 feature id)
package features

// topicRef is one topic subscription flattened out of its feature: its
// key path ("features[1].topics[0]"), the topic and the id of its feature.
type topicRef struct {
	Path    string
	Topic   Topic
	Feature string
}
