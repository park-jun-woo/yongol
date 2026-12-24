//ff:func feature=features type=util control=iteration dimension=1
//ff:what canonStates — 상태 목록을 해시용 맵으로(상태 → 정렬한 다음 상태, 종료 상태는 빈 목록, 상태가 없으면 nil)
package features

// canonStates turns states into state → sorted next states. A final state
// maps to an empty, non-nil list, so "[]" and null hash alike; no states
// gives nil (omitted).
func canonStates(states []State) map[string][]string {
	if len(states) == 0 {
		return nil
	}
	out := make(map[string][]string, len(states))
	for _, s := range states {
		out[s.Name] = append([]string{}, sortedCopy(s.Next)...)
	}
	return out
}
