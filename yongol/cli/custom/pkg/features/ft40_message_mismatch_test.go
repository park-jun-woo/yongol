//ff:func feature=features type=test control=sequence
//ff:what FTV-028 — 같은 토픽의 발행·구독 message가 다르면 찾고 같으면 넘긴다
package features

import (
	"strings"
	"testing"
)

func TestFt40MessageMismatch(t *testing.T) {
	got := ft40MessageMismatch(pubsubFeatures(t))
	expectFindings(t, got, "features[0].ops[0].publish[0].message")
	if !strings.Contains(got[0].Message, `op "ExecuteWorkflow" publishes "workflow.executed" with message {status: string, workflow_id: int64}, but handle "Deliver" subscribes with {workflow_id: int64}`) {
		t.Errorf("message: %s", got[0].Message)
	}
}
