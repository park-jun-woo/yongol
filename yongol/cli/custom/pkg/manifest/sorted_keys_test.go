//ff:func feature=manifest type=test control=sequence
//ff:what sortedKeys — 맵 키를 정렬해 돌려준다
package manifest

import (
	"reflect"
	"testing"
)

func TestSortedKeys(t *testing.T) {
	if got := sortedKeys(map[string]int{"b": 1, "a": 2, "c": 3}); !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Errorf("got %v", got)
	}
}
