//ff:type feature=features type=model
//ff:what State — 상태 하나와 그 상태에서 갈 수 있는 다음 상태들(빈 목록 = 종료 상태)
package features

// State is one state of a stateful table and the states a row in it can
// move to next. An empty Next marks a final state. Only the structure is
// declared here; who may make a transition and what must hold for it is
// the TANGDOWN profile's concern.
type State struct {
	Name string   // state value as stored in the status column
	Next []string // states reachable in one transition; empty for a final state
}
