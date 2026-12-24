//ff:func feature=tangdown type=test control=sequence
//ff:what stateNames — 상태 이름 → 다음 상태 집합, 끝 상태는 빈 집합, 되풀이는 앞선 것
package tangdown

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
)

func TestStateNames(t *testing.T) {
	got := stateNames([]features.State{{Name: "a", Next: []string{"b"}}, {Name: "b"}, {Name: "a", Next: []string{"c"}}})
	if len(got) != 2 || !got["a"]["b"] || got["a"]["c"] || got["b"] == nil || len(got["b"]) != 0 {
		t.Errorf("stateNames = %v", got)
	}
}
