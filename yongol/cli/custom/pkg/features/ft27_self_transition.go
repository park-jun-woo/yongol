//ff:func feature=features type=rule control=iteration dimension=1
//ff:what FTV-019 — 상태가 자기 자신을 다음 상태로 적으면 check(전이가 아니라 조건이다)
package features

// ft27SelfTransition finds a state listed among its own next states. A
// transition changes the state; "this operation runs only in state X"
// (the legacy stateDiagram's "X --> X: Op") is a condition and belongs to
// TANGDOWN, so features would show people a loop that changes nothing.
func ft27SelfTransition(doc *Document) []finding {
	var out []finding
	for _, key := range sortedKeys(doc.Tables) {
		out = append(out, selfTransitions(key, doc.Tables[key])...)
	}
	return out
}
