//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what graph.addSupersedes — 규칙 하나의 우선순위(supersedes) 간선을 잇는다
package manifest

// addSupersedes adds the supersede edges of rule r. Both ends must be graph
// rules; the rules table test enforces it.
func (gr *graph) addSupersedes(r rule) {
	for _, target := range r.Supersedes {
		gr.counters[r.ID].Supersedes(gr.counters[target])
	}
}
