//ff:func feature=features type=util control=iteration dimension=2
//ff:what undefinedNext — 테이블 하나에서 선언되지 않은 상태로 가는 전이마다 발견을 만든다
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// undefinedNext reports every next state of table key that is not one of
// its states. Empty items are FTV-008's.
func undefinedNext(key string, t Table) []finding {
	var out []finding
	declared := keyPresent(stateNexts(t.States))
	for _, s := range t.States {
		p := join("tables."+key+".states", s.Name)
		for i, next := range s.Next {
			if !featureVerdict(policy.CheckingFTV018, map[string]any{"next": next, "declared": declared(next)}) {
				continue
			}
			out = append(out, finding{Path: fmt.Sprintf("%s[%d]", p, i), Message: fmt.Sprintf("table %q: state %q moves to %q, which is not one of its states", key, s.Name, next), Advice: fmt.Sprintf("Declare %q as a state or remove it from the next states of %q", next, s.Name)})
		}
	}
	return out
}
