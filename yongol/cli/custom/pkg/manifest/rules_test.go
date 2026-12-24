//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what rules — 규칙 표 일관성: ID 유일, 그래프 경로는 면제·우선순위·lint 중 하나가 있을 때만, 우선순위 대상은 그래프 규칙
package manifest

import "testing"

func TestRules(t *testing.T) {
	seen := map[RuleID]rule{}
	for _, r := range rules {
		seen[r.ID] = r
	}
	for _, r := range rules {
		checkRuleRow(t, r, seen)
	}
}
