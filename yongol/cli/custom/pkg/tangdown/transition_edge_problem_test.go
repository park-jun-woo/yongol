//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what transitionEdgeProblem — 간선·자기 상태 조건은 "", 상태 없는 테이블·선언 안 된 상태·간선 아님은 까닭
package tangdown

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
)

func TestTransitionEdgeProblem(t *testing.T) {
	states := stateNames([]features.State{{Name: "contracted", Next: []string{"occupied"}}, {Name: "occupied", Next: []string{"ended"}}, {Name: "ended"}})
	cases := []struct {
		from, to string
		states   map[string]map[string]bool
		want     string
	}{
		{"contracted", "occupied", states, ""},
		{"occupied", "occupied", states, ""},
		{"contracted", "ended", states, "is no edge"},
		{"contracted", "void", states, "does not declare"},
		{"void", "void", states, "does not declare"},
		{"a", "b", nil, "declares no states"},
	}
	for _, c := range cases {
		got := transitionEdgeProblem(Transition{Table: "contracts", From: c.from, To: c.to}, c.states)
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s → %s = %q, want %q", c.from, c.to, got, c.want)
		}
	}
}
