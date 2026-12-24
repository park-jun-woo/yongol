//ff:func feature=tangdown type=util control=selection
//ff:what transitionEdgeProblem — 전이 하나가 그 테이블의 features 상태와 어긋나는 까닭(맞으면 "")
package tangdown

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/tangdown/internal/tangdown"
)

// transitionEdgeProblem says why the transition t disagrees with the
// features states of its table (state name → next states, stateNames),
// or "" when it agrees: the table has no states, a state is not
// declared, or the move is no features edge. "X → X" is a state
// condition, not an edge: only X must be declared (features FTV-019).
func transitionEdgeProblem(t Transition, states map[string]map[string]bool) string {
	nexts, fromOK := states[t.From]
	_, toOK := states[t.To]
	if !judge(policy.CheckingYGV042, map[string]any{
		"fromKnown":   fromOK,
		"toKnown":     toOK,
		"counterpart": nexts[t.To],
		"from":        t.From,
		"to":          t.To,
	}) {
		return ""
	}
	switch {
	case len(states) == 0:
		return fmt.Sprintf("table %q declares no states in features, but services/%s.md has the transition case %q", t.Table, t.Table, t.From+arrow+t.To)
	case !fromOK || !toOK:
		return fmt.Sprintf("transition case %q of table %q names a state that features tables.%s.states does not declare", t.From+arrow+t.To, t.Table, t.Table)
	default:
		return fmt.Sprintf("transition case %q of table %q is no edge of features tables.%s.states (%q does not list %q as a next state)", t.From+arrow+t.To, t.Table, t.Table, t.From, t.To)
	}
}
