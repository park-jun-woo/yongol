//ff:func feature=manifest type=test control=sequence
//ff:what exempts — 면제 조건이 성립할 때만 선다
package manifest

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestExempts(t *testing.T) {
	ctx := tangine.NewContext()
	ctx.Set(factsKey, &Facts{Cond: Conditions{Proxy: true}})
	if v, _ := exempts(ctx, tangine.Backing{node{Kind: kindCond, Name: string(XProxy)}}); v != 1 {
		t.Error("X-PROXY must hold")
	}
	if v, _ := exempts(ctx, tangine.Backing{node{Kind: kindCond, Name: string(XMFAOff)}}); v != -1 {
		t.Error("X-MFA-OFF must not hold")
	}
}
