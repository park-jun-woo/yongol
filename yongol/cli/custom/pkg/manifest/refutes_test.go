//ff:func feature=manifest type=test control=sequence
//ff:what refutes — 규칙의 발견이 있으면 서고 발견을 근거로 낸다
package manifest

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestRefutes(t *testing.T) {
	ctx := tangine.NewContext()
	ctx.Set(factsKey, &Facts{Findings: map[RuleID][]Finding{"MFV-006": {{Path: "backend.auth"}}}})
	if v, ev := refutes(ctx, tangine.Backing{node{Kind: kindRule, Name: "MFV-006"}}); v != 1 || len(ev.([]Finding)) != 1 {
		t.Errorf("refutes MFV-006 = %v, %v", v, ev)
	}
	if v, _ := refutes(ctx, tangine.Backing{node{Kind: kindRule, Name: "MFV-007"}}); v != -1 {
		t.Error("a rule without findings must not refute")
	}
}
