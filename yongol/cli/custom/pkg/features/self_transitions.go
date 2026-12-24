//ff:func feature=features type=util control=iteration dimension=2
//ff:what selfTransitions — 테이블 하나에서 자기 자신을 다음 상태로 적은 곳마다 발견을 만든다
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// selfTransitions reports every state of table key that lists itself as a
// next state.
func selfTransitions(key string, t Table) []finding {
	var out []finding
	for _, s := range t.States {
		p := join("tables."+key+".states", s.Name)
		for i, next := range s.Next {
			if !featureVerdict(policy.CheckingFTV019, map[string]any{"next": next, "state": s.Name}) {
				continue
			}
			out = append(out, finding{Path: fmt.Sprintf("%s[%d]", p, i), Message: fmt.Sprintf("table %q: state %q lists itself as a next state", key, s.Name), Advice: "Remove it: staying in a state is not a transition. That an operation may run only in this state is a condition, written in TANGDOWN"})
		}
	}
	return out
}
