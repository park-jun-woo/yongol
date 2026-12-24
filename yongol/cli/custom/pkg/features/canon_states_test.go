//ff:func feature=features type=test control=sequence
//ff:what canonStates — 상태 → 정렬한 다음 상태 사본(원본 그대로), 종료 상태는 null이든 []이든 빈 목록, 상태가 없으면 nil
package features

import (
	"encoding/json"
	"testing"
)

func TestCanonStates(t *testing.T) {
	in := []State{{Name: "b", Next: []string{"c", "a"}}, {Name: "a"}, {Name: "c", Next: []string{}}}
	b, _ := json.Marshal(canonStates(in))
	if string(b) != `{"a":[],"b":["a","c"],"c":[]}` {
		t.Errorf("got %s", b)
	}
	if in[0].Next[0] != "c" {
		t.Error("the input must not be sorted in place")
	}
	if canonStates(nil) != nil || canonStates([]State{}) != nil {
		t.Error("no states must be nil")
	}
}
