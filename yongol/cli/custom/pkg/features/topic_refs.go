//ff:func feature=features type=util control=iteration dimension=2
//ff:what topicRefs — 모든 feature의 구독 토픽을 원문 순서로 펼친다
package features

import "fmt"

// topicRefs lists every topic subscription of every feature in source
// order.
func topicRefs(doc *Document) []topicRef {
	var out []topicRef
	for i, f := range doc.Features {
		for j, t := range f.Topics {
			out = append(out, topicRef{Path: fmt.Sprintf("features[%d].topics[%d]", i, j), Topic: t, Feature: f.ID})
		}
	}
	return out
}
