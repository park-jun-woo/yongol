//ff:func feature=tgmo type=test control=sequence
//ff:what sortedKeys — 원소를 정렬해서
package tgmo

import (
	"slices"
	"testing"
)

func TestSortedKeys(t *testing.T) {
	if got := sortedKeys(map[string]bool{"b": true, "a": false}); !slices.Equal(got, []string{"a", "b"}) {
		t.Fatalf("keys: %v", got)
	}
}
