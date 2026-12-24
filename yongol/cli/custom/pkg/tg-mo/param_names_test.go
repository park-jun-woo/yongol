//ff:func feature=tgmo type=test control=sequence
//ff:what paramNames — 쓴 그대로 목록과 squash 집합
package tgmo

import (
	"slices"
	"testing"
)

func TestParamNames(t *testing.T) {
	names, set := paramNames([]queryParam{{Name: "user_id"}, {Name: "id"}})
	if !slices.Equal(names, []string{"user_id", "id"}) || len(set) != 2 || !set["userid"] {
		t.Fatalf("names: %v %v", names, set)
	}
}
