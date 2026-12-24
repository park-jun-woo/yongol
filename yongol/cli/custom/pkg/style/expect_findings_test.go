//ff:func feature=style type=test-helper control=iteration dimension=1
//ff:what expectFindings — 발견의 위치("3:5")가 기대와 순서까지 같은지 본다
package style

import (
	"fmt"
	"testing"
)

// expectFindings asserts that the findings are exactly at want, each
// "line:col", in order.
func expectFindings(t *testing.T, got []finding, want ...string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d findings %+v, want %v", len(got), got, want)
	}
	for i, f := range got {
		if pos := fmt.Sprintf("%d:%d", f.Pos.Line, f.Pos.Col); pos != want[i] {
			t.Errorf("finding %d at %s, want %s (%s)", i, pos, want[i], f.Message)
		}
	}
}
