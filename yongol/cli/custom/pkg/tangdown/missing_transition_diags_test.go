//ff:func feature=tangdown type=test control=sequence
//ff:what YGV-042 — 전이 사안 없는 features 간선은 그 상태 위치에, 자기 자신 간선과 있는 간선은 조용
package tangdown

import (
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestMissingTransitionDiags(t *testing.T) {
	have := map[string]bool{"contracts\x00occupied → ended": true}
	got := missingTransitionDiags(reachCatalog("ended", "occupied", "contracted"), "contracts", have)
	var occupied []string
	for _, d := range got {
		if d.Pos.Line == 5 {
			occupied = append(occupied, d.Message)
		}
		if d.Code != CodeStateEdges || d.Level != diagnostic.LevelCheck {
			t.Errorf("diag = %+v", d)
		}
	}
	if len(got) != 3 || len(occupied) != 1 || !strings.Contains(occupied[0], `"occupied → contracted"`) {
		t.Errorf("got %v", got)
	}
}
