//ff:func feature=features type=test control=sequence
//ff:what reachableStates — 첫 상태에서 전이를 따라 닿는 상태(순환·선언 안 된 대상 포함), 첫 상태로 돌아오는 전이만 있는 상태는 빠지고, 상태가 없으면 빈 집합
package features

import (
	"maps"
	"testing"
)

func TestReachableStates(t *testing.T) {
	got := reachableStates([]State{
		{Name: "a", Next: []string{"b"}},
		{Name: "b", Next: []string{"a", "c", "ghost"}},
		{Name: "c"},
		{Name: "island", Next: []string{"a"}},
	})
	want := map[string]bool{"a": true, "b": true, "c": true, "ghost": true}
	if !maps.Equal(got, want) {
		t.Errorf("got %v", got)
	}
	if got := reachableStates(nil); got == nil || len(got) != 0 {
		t.Errorf("no states: %#v", got)
	}
}
