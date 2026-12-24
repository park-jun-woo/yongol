//ff:func feature=features type=parser control=iteration dimension=1
//ff:what decoder.states — 상태 맵(상태 → 다음 상태 목록)을 적힌 순서대로 []State로. 옛 목록 꼴은 FTP-008
package features

import (
	"reflect"

	"gopkg.in/yaml.v3"
)

// stateListType is the Go type of Table.States, decoded by states.
var stateListType = reflect.TypeOf([]State(nil))

// states decodes the mapping "state: [next states]" into v ([]State) in
// source order, so the first state stays the initial one. Each state key
// is recorded at path.<state> and each next state at path.<state>[i]. A
// null list ("거래완료:") is a final state, like "[]". The old list form
// ("states: [a, b]") is not read: it has no transitions to approve.
func (d *decoder) states(n *yaml.Node, path string, v reflect.Value) {
	if n.Kind == yaml.SequenceNode {
		d.legacyStates(n, path)
		return
	}
	if n.Kind != yaml.MappingNode {
		d.typeError(n, path, "a mapping from each state to its next states")
		return
	}
	out := make([]State, 0, len(n.Content)/2)
	seen := map[string]*yaml.Node{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if !d.key(n.Content[i], path, seen) {
			continue
		}
		s := State{Name: unalias(n.Content[i]).Value}
		d.value(n.Content[i+1], join(path, s.Name), reflect.ValueOf(&s.Next).Elem())
		out = append(out, s)
	}
	v.Set(reflect.ValueOf(out))
}
