//ff:func feature=manifest type=rule control=sequence
//ff:what refutes — 반박(counter): 그 규칙의 탐지 함수가 위반을 찾았으면 선다(+1), 아니면 -1. 근거는 발견 목록
package manifest

import "github.com/tangine/tangine/go/pkg/tangine"

// refutes is the counter of every graph rule. It applies (+1) when the
// rule's detector found violations, -1 otherwise; the findings are its
// evidence.
func refutes(ctx tangine.Context, backing tangine.Backing) (float64, any) {
	found := factsOf(ctx).Findings[RuleID(nodeOf(backing).Name)]
	if len(found) > 0 {
		return 1, found
	}
	return -1, found
}
