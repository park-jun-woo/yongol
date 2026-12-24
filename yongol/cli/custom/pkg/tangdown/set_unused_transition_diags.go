//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGL-004 — 어느 op·처리기 문서도 판정하지 않는 자원 문서의 전이 사안
package tangdown

import (
	"fmt"
	"maps"

	policy "github.com/park-jun-woo/yongol/pkg/tangdown/internal/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// unusedTransitionDiags reports every transition case of the resource
// documents of s that no operation or handler document judges
// (Document.reachedCases from every endpoint document). YGL-004, legacy
// XSM-23; a lint: the case is dead, not a broken reference.
func (s *Set) unusedTransitionDiags() []diagnostic.Diagnostic {
	index := s.caseIndex()
	used := map[string]bool{}
	for _, ep := range s.endpoints() {
		maps.Copy(used, ep[0].Doc.reachedCases(index))
	}

	var out []diagnostic.Diagnostic
	for _, t := range s.Transitions() {
		name := t.From + arrow + t.To
		if !judge(policy.CheckingYGL004, map[string]any{"reached": used[caseKey(t.Table, name)]}) {
			continue
		}
		msg := fmt.Sprintf("transition case %q of table %q is judged by no operation or handler document", name, t.Table)
		out = append(out, validateDiag(t.Pos, CodeUnusedTransition, msg, "Judge it in the op that makes the move, or remove it with its features edge"))
	}
	return out
}
