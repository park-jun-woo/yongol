//ff:func feature=features type=test control=sequence
//ff:what requiredStates — 상태 순서로 빈 상태 이름과 다음 상태 목록의 빈 항목을 찾는다
package features

import "testing"

func TestRequiredStates(t *testing.T) {
	got := requiredStates("tables.posts.states", []State{{Name: "a", Next: []string{"b", ""}}, {Name: "", Next: []string{""}}, {Name: "b"}})
	expectFindings(t, got, "tables.posts.states.a[1]", "tables.posts.states.", "tables.posts.states.[0]")
	if got[1].Message != "tables.posts.states has a state with an empty name" || got[0].Message != "tables.posts.states.a has an empty item" {
		t.Errorf("messages: %+v", got)
	}
	expectFindings(t, requiredStates("p", nil))
}
