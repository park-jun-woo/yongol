//ff:func feature=manifest type=test control=sequence
//ff:what node.SpecName — 노드 종류를 돌려준다
package manifest

import "testing"

func TestNodeSpecName(t *testing.T) {
	if got := (node{Kind: kindCond, Name: "X"}).SpecName(); got != kindCond {
		t.Errorf("got %q", got)
	}
}
