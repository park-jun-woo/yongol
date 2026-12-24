//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what buildGraph — 규칙 표의 그래프 규칙으로 판정 그래프를 만든다(반박·면제·면제 목록·우선순위 간선)
package manifest

import "github.com/tangine/tangine/go/pkg/tangine"

// buildGraph builds the judgment graph from the graph rules of rs.
func buildGraph(rs []rule, claim node) *graph {
	gr := &graph{
		g:        tangine.NewGraph("manifest/" + claim.Name + "/" + claim.Level),
		warrants: map[node]*tangine.Rule{},
		counters: map[RuleID]*tangine.Rule{},
		excepts:  map[Cond]*tangine.Rule{},
	}
	for _, r := range rs {
		if r.Graph {
			gr.addRule(r, claim)
		}
	}
	for _, r := range rs {
		gr.addSupersedes(r)
	}
	return gr
}
