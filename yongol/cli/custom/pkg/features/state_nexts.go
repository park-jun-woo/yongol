//ff:func feature=features type=util control=iteration dimension=1
//ff:what stateNexts — 상태 목록의 이름 → 다음 상태 목록(앞선 것이 이긴다)
package features

// stateNexts maps each state name to its next states. A name written
// twice cannot be parsed (FTP-005); for a hand-built list the first wins.
func stateNexts(states []State) map[string][]string {
	out := make(map[string][]string, len(states))
	for _, s := range states {
		if _, ok := out[s.Name]; !ok {
			out[s.Name] = s.Next
		}
	}
	return out
}
