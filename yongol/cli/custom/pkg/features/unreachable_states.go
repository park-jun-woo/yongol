//ff:func feature=features type=util control=iteration dimension=1
//ff:what unreachableStates — 테이블 하나에서 시작 상태로부터 닿지 않는 상태마다 발견을 만든다
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// unreachableStates reports every state of table key that no chain of
// transitions from the initial state reaches. Unnamed states are FTV-008's.
func unreachableStates(key string, t Table) []finding {
	var out []finding
	reach := reachableStates(t.States)
	for _, s := range t.States {
		if !featureVerdict(policy.CheckingFTL006, map[string]any{"reachable": reach[s.Name], "state": s.Name}) {
			continue
		}
		out = append(out, finding{Path: join("tables."+key+".states", s.Name), Message: fmt.Sprintf("table %q: state %q cannot be reached from the initial state %q", key, s.Name, initialState(t.States)), Advice: "List it among the next states of a reachable state, or remove it; the first state written is where a new row starts"})
	}
	return out
}
