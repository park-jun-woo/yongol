//ff:func feature=features type=test control=sequence
//ff:what FTV-029 — 구독자 없는 발행과 발행자 없는 구독을 찾고 빈 토픽(FTV-008)은 넘긴다
package features

import (
	"strings"
	"testing"
)

func TestFt41TopicCounterpart(t *testing.T) {
	got := ft41TopicCounterpart(pubsubFeatures(t))
	expectFindings(t, got, "features[0].ops[0].publish[1].topic", "features[1].topics[2].topic")
	if !strings.Contains(got[0].Message, `op "ExecuteWorkflow" publishes "orphan.sent", which no feature subscribes to`) || !strings.Contains(got[1].Message, `handle "ExecuteWorkflow" subscribes to "nobody.sent", which no op publishes`) {
		t.Errorf("messages: %v", got)
	}
}
