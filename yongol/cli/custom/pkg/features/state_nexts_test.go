//ff:func feature=features type=test control=sequence
//ff:what stateNexts — 상태 이름 → 다음 상태 목록, 종료 상태도 키로 있고, 같은 이름이 두 번이면 앞선 것이 이긴다
package features

import "testing"

func TestStateNexts(t *testing.T) {
	got := stateNexts([]State{{Name: "a", Next: []string{"b"}}, {Name: "b"}, {Name: "a", Next: []string{"c"}}})
	if len(got) != 2 || got["a"][0] != "b" || got["b"] != nil {
		t.Errorf("got %v", got)
	}
	if _, ok := got["b"]; !ok {
		t.Error("a final state must be a key")
	}
	if len(stateNexts(nil)) != 0 {
		t.Error("no states")
	}
}
