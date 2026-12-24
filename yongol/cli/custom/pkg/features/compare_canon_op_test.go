//ff:func feature=features type=test control=sequence
//ff:what compareCanonOp — op 이름으로만 견준다(앞·뒤·같음)
package features

import "testing"

func TestCompareCanonOp(t *testing.T) {
	a, b := canonOp{Op: "CreatePost", Path: "Z"}, canonOp{Op: "ListPosts", Path: "A"}
	if compareCanonOp(a, b) >= 0 || compareCanonOp(b, a) <= 0 || compareCanonOp(a, canonOp{Op: "CreatePost"}) != 0 {
		t.Error("ops must be ordered by op only")
	}
}
