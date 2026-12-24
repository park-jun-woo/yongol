//ff:func feature=features type=test control=sequence
//ff:what emptyItems — 목록의 빈 문자열 항목마다 path[i]에 발견을 만든다, 빈 목록은 발견 0
package features

import "testing"

func TestEmptyItems(t *testing.T) {
	got := emptyItems("tables.posts.states", []string{"", "판매중", ""})
	expectFindings(t, got, "tables.posts.states[0]", "tables.posts.states[2]")
	if got[0].Message != "tables.posts.states has an empty item" {
		t.Errorf("message: %q", got[0].Message)
	}
	expectFindings(t, emptyItems("x", nil))
}
