//ff:func feature=features type=util control=sequence
//ff:what initialState — 시작 상태(처음 적은 상태)의 이름. 상태가 없으면 ""
package features

// initialState names the state a new row starts in: the first one
// written. It is "" when the table has no states.
func initialState(states []State) string {
	if len(states) == 0 {
		return ""
	}
	return states[0].Name
}
