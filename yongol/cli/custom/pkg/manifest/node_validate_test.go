//ff:func feature=manifest type=test control=sequence
//ff:what node.Validate — 이름 없는 노드는 오류
package manifest

import "testing"

func TestNodeValidate(t *testing.T) {
	if (node{Kind: kindRule}).Validate() == nil {
		t.Error("a node without a name must be rejected")
	}
	if err := (node{Kind: kindRule, Name: "A"}).Validate(); err != nil {
		t.Error(err)
	}
}
