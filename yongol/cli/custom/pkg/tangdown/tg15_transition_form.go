//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGV-015 — 전이 사안 "A → B"의 일반 노드가 하나가 아니거나 그 규칙이 from 상태 꼴 호스트 규칙(state IsCurrentState, expression Equals)이 아니다
package tangdown

import "fmt"

// tg15TransitionForm checks the fixed transition form (GRAMMAR.md):
// exactly one general node, bound to a host rule that tests the
// from-state on the subject's row (fromStateCompare).
func tg15TransitionForm(d *Document) []finding {
	if d.Kind != KindResource {
		return nil
	}
	rules := ruleIndex(d.AST)
	var out []finding
	for _, c := range d.AST.Cases {
		from, _, ok := transitionName(c.Name)
		if !ok {
			continue
		}
		if _, ok := d.fromStateColumn(c, from, rules); !ok {
			out = append(out, finding{At: orLine(c.NameSpan, c.Line), Message: fmt.Sprintf("transition case %q must have exactly one general rule that tests the from-state: {from: %q, current-state: 맥락[%q][\"<열>\"]} with tangstd state.IsCurrentState (or {value: …, target: %q} with expression.Equals)", c.Name, from, rowKey(d.AST.Subject), from), Advice: "Declare the from-state rule in tangdown:규칙 and make it the case's only general rule; put other conditions of the transition in except rules"})
		}
	}
	return out
}
