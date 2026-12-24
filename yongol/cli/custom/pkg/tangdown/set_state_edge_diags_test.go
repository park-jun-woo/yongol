//ff:func feature=tangdown type=test control=sequence
//ff:what YGV-042 — 전이 사안 집합과 features 간선 집합이 같으면 조용, 간선 아닌 전이는 사안에, 사안 없는 간선은 카탈로그에
package tangdown

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
)

func TestSetStateEdgeDiags(t *testing.T) {
	s := reachSet(t)
	if got := s.stateEdgeDiags(reachCatalog("ended")); len(got) != 0 {
		t.Errorf("same edges: %v", got)
	}
	got := s.stateEdgeDiags(reachCatalog("ended", "contracted"))
	if len(got) != 1 || got[0].Pos.Line != 5 || got[0].Code != CodeStateEdges {
		t.Errorf("missing case: %v", got)
	}
	f := reachCatalog("ended")
	f.Tables["contracts"] = features.Table{States: []features.State{{Name: "contracted", Next: []string{"occupied"}}, {Name: "occupied", Next: []string{"ended"}}, {Name: "ended"}}}
	got = s.stateEdgeDiags(f)
	if len(got) != 1 || got[0].Pos.File != "services/contracts.md" || got[0].Message != `transition case "contracted → ended" of table "contracts" is no edge of features tables.contracts.states ("contracted" does not list "ended" as a next state)` {
		t.Errorf("no edge: %v", got)
	}
}
