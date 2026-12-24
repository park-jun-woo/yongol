//ff:func feature=manifest type=rule control=sequence
//ff:what exempts — 면제(except): 그 조건이 성립하면(+1) 연결된 반박을 꺾는다. 아니면 -1
package manifest

import "github.com/tangine/tangine/go/pkg/tangine"

// exempts is the except node of an exemption condition: +1 when the
// condition holds, -1 otherwise.
func exempts(ctx tangine.Context, backing tangine.Backing) (float64, any) {
	if factsOf(ctx).Cond.holds(Cond(nodeOf(backing).Name)) {
		return 1, nil
	}
	return -1, nil
}
