//ff:func feature=features type=test control=sequence
//ff:what requiredTopics — 빈 발행 topic, 빈 구독 topic·handle을 찾는다
package features

import "testing"

func TestRequiredTopics(t *testing.T) {
	expectFindings(t, requiredTopics(pubsubFeatures(t)), "features[0].ops[0].publish[2].topic", "features[1].topics[4].topic", "features[1].topics[4].handle")
}
