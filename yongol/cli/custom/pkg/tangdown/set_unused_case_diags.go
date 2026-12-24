//ff:func feature=tangdown type=rule control=iteration dimension=2
//ff:what YGL-006 — 어느 op·처리기 문서도 판정하지 않는 자원 문서의 사안(전이 사안 밖: 권한 같은 일반 공유 판정)
package tangdown

import (
	"fmt"
	"maps"

	policy "github.com/park-jun-woo/yongol/pkg/tangdown/internal/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// unusedCaseDiags reports every case of the resource documents of s that
// is not a transition (transitionName) and that no operation or handler document judges
// (Document.reachedCases from every endpoint document): a shared judgment
// - a permission, a row check - that guards nothing. Transition cases are
// YGL-004's. YGL-006, legacy XSP-29; a lint: the case is dead, not a
// broken reference.
func (s *Set) unusedCaseDiags() []diagnostic.Diagnostic {
	index := s.caseIndex()
	used := map[string]bool{}
	for _, ep := range s.endpoints() {
		maps.Copy(used, ep[0].Doc.reachedCases(index))
	}
	var out []diagnostic.Diagnostic
	for _, d := range s.Docs {
		if d.AST == nil || d.Kind != KindResource {
			continue
		}
		for _, c := range d.AST.Cases {
			if _, _, transition := transitionName(c.Name); !judge(policy.CheckingYGL006, map[string]any{
				"reached":    used[caseKey(d.AST.Subject, c.Name)],
				"transition": transition,
			}) {
				continue
			}
			pos, _ := d.at(orLine(c.NameSpan, c.Line))
			msg := fmt.Sprintf("case %q of resource document %q is judged by no operation or handler document", c.Name, d.AST.Subject)
			out = append(out, validateDiag(pos, CodeUnusedCase, msg, "Judge it in the operations it guards (`자원`.`<사안>` 이 아니면 {code: …, message: …} 로 `error`.`Response` 한다), or remove it"))
		}
	}
	return out
}
