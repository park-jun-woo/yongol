//ff:func feature=features type=test control=sequence
//ff:what FTV-026 — op 이름이나 앞선 handle과 같은 handle을 찾고 빈 handle은 넘긴다
package features

import (
	"strings"
	"testing"
)

func TestFt38HandleUnique(t *testing.T) {
	got := ft38HandleUnique(pubsubFeatures(t))
	expectFindings(t, got, "features[1].topics[2].handle", "features[1].topics[3].handle")
	if !strings.Contains(got[0].Message, `handle "ExecuteWorkflow" is already used (first at`) {
		t.Errorf("message: %s", got[0].Message)
	}
}
