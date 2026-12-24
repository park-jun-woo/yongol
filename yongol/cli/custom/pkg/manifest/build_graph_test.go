//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what buildGraph — 그래프 규칙마다 반박 노드 하나, 쓰인 면제 조건마다 except 노드 하나, 그래프당 warrant 하나
package manifest

import "testing"

func TestBuildGraph(t *testing.T) {
	gr := buildGraph(rules, node{Kind: kindInvariant, Name: "all rules", Level: "check"})
	graphRules, conds, warrants := 0, map[Cond]bool{}, map[node]bool{}
	for _, r := range rules {
		if !r.Graph {
			continue
		}
		graphRules++
		warrants[node{Kind: kindInvariant, Name: string(r.Invariant), Level: string(r.level())}] = true
		for _, x := range r.Except {
			conds[x] = true
		}
	}
	if len(gr.counters) != graphRules || len(gr.excepts) != len(conds) || len(gr.warrants) != 1 {
		t.Errorf("counters %d/%d excepts %d/%d warrants %d/%d", len(gr.counters), graphRules, len(gr.excepts), len(conds), len(gr.warrants), 1)
	}
	entries, err := manifestTraces(rules, &Facts{})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		n := nodeOf(e.Backing)
		if n.Kind != kindInvariant {
			continue
		}
		if !warrants[n] {
			t.Fatalf("unexpected or duplicate claim: %v", n)
		}
		delete(warrants, n)
	}
	if len(warrants) != 0 {
		t.Fatalf("missing claims: %v", warrants)
	}
}
