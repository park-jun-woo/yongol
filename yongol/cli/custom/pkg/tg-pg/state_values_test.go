//ff:func feature=tgpg type=test control=sequence
//ff:what stateValues — 같은 이름 테이블들의 enum CHECK 값 합집합, 하나도 없으면 false
package tgpg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestStateValues(t *testing.T) {
	defs := []schema.Table{{Checks: []schema.Check{{Column: "user_state", Values: []string{"a"}}}}, {}, {Checks: []schema.Check{{Column: "user_state", Values: []string{"b"}}}}}
	if got, ok := stateValues(defs, "user-state"); !ok || len(got) != 2 || !got["a"] || !got["b"] {
		t.Errorf("union: %v %v", got, ok)
	}
	if got, ok := stateValues(defs[1:2], "user-state"); ok || len(got) != 0 {
		t.Errorf("none: %v %v", got, ok)
	}
}
