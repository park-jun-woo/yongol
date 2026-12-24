//ff:func feature=features type=util control=iteration dimension=1
//ff:what duplicateNext — 상태마다 다음 상태 목록에서 되풀이된 항목을 찾는다
package features

// duplicateNext reports every next state listed twice for one state of
// the states mapping at path.
func duplicateNext(path string, states []State) []finding {
	var out []finding
	for _, s := range states {
		out = append(out, duplicateItems(join(path, s.Name), s.Next)...)
	}
	return out
}
