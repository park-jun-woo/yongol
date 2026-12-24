//ff:func feature=manifest type=rule control=sequence
//ff:what waived — 프로젝트 면제(except): Options.Waive에 그 lint 규칙이 있으면 꺾는다(+1), 아니면 -1. 근거는 사유
package manifest

import "github.com/tangine/tangine/go/pkg/tangine"

// waived is the except node of a project waiver for one lint rule: +1
// when Options.Waive names it, -1 otherwise. The reason is its evidence.
func waived(ctx tangine.Context, backing tangine.Backing) (float64, any) {
	reason, ok := factsOf(ctx).Waived[RuleID(nodeOf(backing).Name)]
	if ok {
		return 1, reason
	}
	return -1, reason
}
