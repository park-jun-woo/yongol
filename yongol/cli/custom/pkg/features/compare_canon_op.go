//ff:func feature=features type=util control=sequence
//ff:what compareCanonOp — 해시용 op를 op 이름 순으로 견준다
package features

import "strings"

// compareCanonOp orders canonical ops by op.
func compareCanonOp(a, b canonOp) int {
	return strings.Compare(a.Op, b.Op)
}
