//ff:func feature=features type=util control=iteration dimension=1
//ff:what reachableStates — 시작 상태(첫 상태)에서 전이를 따라 닿는 상태 집합(시작 상태 포함)
package features

// reachableStates returns the states reachable from the initial state
// (the first one) by following transitions, the initial state included.
// It is empty when there are no states.
func reachableStates(states []State) map[string]bool {
	seen := map[string]bool{}
	if len(states) == 0 {
		return seen
	}
	next := stateNexts(states)
	queue := unseenStates([]string{states[0].Name}, seen)
	for i := 0; i < len(queue); i++ {
		queue = append(queue, unseenStates(next[queue[i]], seen)...)
	}
	return seen
}
