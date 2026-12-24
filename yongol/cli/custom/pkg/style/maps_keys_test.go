//ff:func feature=style type=test control=sequence
//ff:what mapsKeys — 맵 키를 빠짐없이 내놓고 빈 맵은 아무것도 내놓지 않는가
package style

import (
	"slices"
	"testing"
)

func TestMapsKeys(t *testing.T) {
	got := slices.Sorted(mapsKeys(map[string]int{"b": 2, "a": 1, "c": 3}))
	if !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("keys = %q", got)
	}
	if got := slices.Collect(mapsKeys(map[string]*Sheet(nil))); len(got) != 0 {
		t.Errorf("nil map keys = %q", got)
	}
}
