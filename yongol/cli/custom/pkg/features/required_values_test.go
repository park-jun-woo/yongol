//ff:func feature=features type=test control=sequence
//ff:what requiredValues — 값이 빈 키만 path.키에 "주인 키 is required"로 순서대로 알린다
package features

import "testing"

func TestRequiredValues(t *testing.T) {
	got := requiredValues("features[0]", "feature", [2]string{"id", ""}, [2]string{"name", "판매글"}, [2]string{"desc", ""})
	expectFindings(t, got, "features[0].id", "features[0].desc")
	if got[0].Message != "feature id is required" || got[0].Advice != "Write a non-empty id" {
		t.Errorf("finding 0: %+v", got[0])
	}
	expectFindings(t, requiredValues("x", "op"))
}
