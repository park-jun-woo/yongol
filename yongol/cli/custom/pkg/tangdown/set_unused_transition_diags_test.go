//ff:func feature=tangdown type=test control=sequence
//ff:what YGL-004 — 어느 op·처리기도 판정하지 않는 전이 사안만 그 사안 위치에 lint
package tangdown

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSetUnusedTransitionDiags(t *testing.T) {
	got := reachSet(t).unusedTransitionDiags()
	if len(got) != 1 || got[0].Code != CodeUnusedTransition || got[0].Level != diagnostic.LevelLint || got[0].Pos.File != "services/contracts.md" || got[0].Message != `transition case "occupied → ended" of table "contracts" is judged by no operation or handler document` {
		t.Errorf("got %v", got)
	}
}
