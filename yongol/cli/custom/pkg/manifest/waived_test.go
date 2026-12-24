//ff:func feature=manifest type=test control=sequence
//ff:what waived — 면제 목록에 있는 규칙이면 서고 사유를 근거로 낸다
package manifest

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestWaived(t *testing.T) {
	ctx := tangine.NewContext()
	ctx.Set(factsKey, &Facts{Waived: map[RuleID]string{"MFL-008": "edge"}})
	if v, ev := waived(ctx, tangine.Backing{node{Kind: kindWaiver, Name: "MFL-008"}}); v != 1 || ev != "edge" {
		t.Errorf("waived MFL-008 = %v, %v", v, ev)
	}
	if v, _ := waived(ctx, tangine.Backing{node{Kind: kindWaiver, Name: "MFL-005"}}); v != -1 {
		t.Error("MFL-005 is not waived")
	}
}
