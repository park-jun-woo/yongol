//ff:func feature=huoa type=rule control=iteration dimension=1
//ff:what HUOAV-007 — smoke.hurl이 부르지 않는 OpenAPI operation(smoke.hurl이 없으면 판정하지 않는다)
package huoa

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/hu-oa/internal/huoa"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// huoav007SmokeMissesOperation reports, at its operationId, each OpenAPI
// operation that no request of smoke.hurl calls. Without a smoke.hurl
// nothing is reported.
func huoav007SmokeMissesOperation(in *input) []finding {

	called := smokeCalled(in.Calls)
	var out []finding
	for i := range in.Operations {
		o := &in.Operations[i]
		ctx := tangine.NewContext()
		ctx.Set("called", called[o])
		ctx.Set("smoke", in.Smoke)
		if score, _ := policy.CheckingHUOAV007(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{Pos: fieldPos(o.Op, "operationId"), Message: fmt.Sprintf("%s is not called by tests/smoke.hurl", opLabel(*o)), Advice: "add a request for the operation to tests/smoke.hurl"})
	}
	return out
}
