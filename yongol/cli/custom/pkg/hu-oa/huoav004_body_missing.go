//ff:func feature=huoa type=rule control=iteration dimension=1
//ff:what HUOAV-004 — 요청 본문이 필수인 operation을 본문 없이 부르면서 2xx를 기대한다
package huoa

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/hu-oa/internal/huoa"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// huoav004BodyMissing reports a request that sends no body (no body, no
// [Form], no [Multipart]) to an operation whose request body is required,
// yet expects a 2xx status. Any other expectation may leave the body out
// on purpose; a request without an operation is HUOAV-001.
func huoav004BodyMissing(in *input) []finding {
	var out []finding
	for _, c := range in.Calls {
		req := c.Entry.Request
		ctx := tangine.NewContext()
		ctx.Set("operationFound", c.Op != nil)
		ctx.Set("requiredBody", c.Op != nil && bodyRequired(c.Op.Op))
		ctx.Set("statusClass", expectedClass(c))
		ctx.Set("requestBody", hasBody(req))
		if score, _ := policy.CheckingHUOAV004(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{Pos: req.Pos, Message: fmt.Sprintf("%s requires a request body, but this request sends none and expects %d", opLabel(*c.Op), c.Entry.Response.Status), Advice: "send the request body the operation requires, or expect the status of a request without it"})
	}
	return out
}
