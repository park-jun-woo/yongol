//ff:func feature=features type=test control=sequence
//ff:what sortedCopy — 정렬한 사본을 돌려주고 원본은 그대로, nil은 nil
package features

import (
	"slices"
	"testing"
)

func TestSortedCopy(t *testing.T) {
	in := []string{"b", "c", "a"}
	got := sortedCopy(in)
	if !slices.Equal(got, []string{"a", "b", "c"}) || !slices.Equal(in, []string{"b", "c", "a"}) {
		t.Errorf("got %v, input %v", got, in)
	}
	if sortedCopy(nil) != nil {
		t.Error("nil must stay nil")
	}
}
