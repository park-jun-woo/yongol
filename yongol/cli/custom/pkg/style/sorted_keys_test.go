//ff:func feature=style type=test control=sequence
//ff:what sortedKeys — 맵 키를 정렬해 돌려주고 빈 맵은 빈 목록인가
package style

import (
	"slices"
	"testing"
)

func TestSortedKeys(t *testing.T) {
	got := sortedKeys(map[string]bool{"public": true, "admin": false, "frontend": true})
	if !slices.Equal(got, []string{"admin", "frontend", "public"}) {
		t.Errorf("sortedKeys = %q", got)
	}
	if got := sortedKeys(map[string]*Sheet(nil)); len(got) != 0 {
		t.Errorf("nil map = %q", got)
	}
}
