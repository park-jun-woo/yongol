//ff:func feature=features type=test control=sequence
//ff:what FTV-027 — 발행·구독 message에서 스칼라 타입이 아닌 필드를 찾는다
package features

import (
	"strings"
	"testing"
)

func TestFt39MessageType(t *testing.T) {
	got := ft39MessageType(pubsubFeatures(t))
	expectFindings(t, got, "features[0].ops[0].publish[1].message.id")
	if !strings.Contains(got[0].Message, `message field id has type "integer", which is not string, int64, int32, bool, uuid`) {
		t.Errorf("message: %s", got[0].Message)
	}
}
