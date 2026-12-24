//ff:func feature=tgpg type=test control=iteration dimension=1
//ff:what missingStates — from·to 순으로 허용 밖 상태, 같은 상태는 한 번
package tgpg

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

func TestMissingStates(t *testing.T) {
	allowed := map[string]bool{"a": true}
	for _, c := range []struct {
		from, to string
		want     []string
	}{{"a", "a", nil}, {"x", "a", []string{"x"}}, {"x", "y", []string{"x", "y"}}, {"x", "x", []string{"x"}}} {
		if got := missingStates(tangdown.Transition{Column: "status", From: c.from, To: c.to}, allowed, true); !slices.Equal(got, c.want) {
			t.Errorf("%s → %s: %v", c.from, c.to, got)
		}
	}
}
