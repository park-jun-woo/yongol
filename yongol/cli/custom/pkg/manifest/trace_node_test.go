//ff:func feature=manifest type=test control=sequence
//ff:what traceNode — 종류·이름이 맞는 항목을 찾고 없으면 false
package manifest

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestTraceNode(t *testing.T) {
	trace := []tangine.TraceEntry{{Name: "a", Backing: tangine.Backing{node{Kind: kindCond, Name: "X"}}}}
	if e, ok := traceNode(trace, kindCond, "X"); !ok || e.Name != "a" {
		t.Errorf("got %+v %v", e, ok)
	}
	if _, ok := traceNode(trace, kindWaiver, "X"); ok {
		t.Error("kind must match")
	}
}
