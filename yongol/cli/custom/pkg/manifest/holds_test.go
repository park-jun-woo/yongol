//ff:func feature=manifest type=test control=sequence
//ff:what holds — 불변식 warrant는 언제나 선다
package manifest

import "testing"

func TestHolds(t *testing.T) {
	if v, ev := holds(nil, nil); v != 1 || ev != nil {
		t.Errorf("holds = %v, %v", v, ev)
	}
}
