//ff:func feature=features type=test control=sequence
//ff:what shiftIndex — 목록 번호만 밀고 그 뒤 경로(안쪽 번호 포함)는 그대로 둔다
package features

import "testing"

func TestShiftIndex(t *testing.T) {
	if got := shiftIndex("features[12].ops[1].data.posts", "features", 3); got != "features[15].ops[1].data.posts" {
		t.Errorf("features: %q", got)
	}
	if got := shiftIndex("features[0]", "features", 2); got != "features[2]" {
		t.Errorf("features[0]: %q", got)
	}
}
