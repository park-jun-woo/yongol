//ff:func feature=features type=test control=sequence
//ff:what FTV-025 — On + PascalCase가 아닌 handle을 찾고 빈 handle(FTV-008)과 맞는 handle은 넘긴다
package features

import (
	"strings"
	"testing"
)

func TestFt37HandlePrefix(t *testing.T) {
	got := ft37HandlePrefix(pubsubFeatures(t))
	expectFindings(t, got, "features[1].topics[1].handle", "features[1].topics[2].handle")
	if !strings.Contains(got[0].Message, `handle "Deliver" must be On followed by a PascalCase name`) {
		t.Errorf("message: %s", got[0].Message)
	}
}
