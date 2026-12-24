//ff:func feature=features type=test control=sequence
//ff:what unseenStates — 아직 보지 않은 이름만 순서대로 돌려주며 본 것으로 표시한다(목록 안 되풀이도 한 번)
package features

import (
	"slices"
	"testing"
)

func TestUnseenStates(t *testing.T) {
	seen := map[string]bool{"a": true}
	got := unseenStates([]string{"a", "b", "c", "b"}, seen)
	if !slices.Equal(got, []string{"b", "c"}) || !seen["b"] || !seen["c"] || len(seen) != 3 {
		t.Errorf("got %v, seen %v", got, seen)
	}
	if unseenStates([]string{"a", "b"}, seen) != nil {
		t.Error("all seen must give nil")
	}
}
