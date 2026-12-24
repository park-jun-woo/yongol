//ff:func feature=huoa type=rule control=iteration dimension=1
//ff:what HUOAV-002 — Hurl이 기대한 상태를 짝지은 operation이 선언하지 않았다(상태·NXX·default 모두 없음)
package huoa

import (
	"fmt"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/hu-oa/internal/huoa"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// huoav002StatusNotDeclared reports a response line whose status the
// called operation does not declare (responseFor). HTTP *, a request
// without a response line and one that calls no operation (HUOAV-001)
// are skipped.
func huoav002StatusNotDeclared(in *input) []finding {
	var out []finding
	for _, c := range in.Calls {
		r := c.Entry.Response
		ctx := tangine.NewContext()
		ctx.Set("operationFound", c.Op != nil)
		ctx.Set("responseFound", r != nil)
		ctx.Set("statusAny", r != nil && r.StatusAny)
		ctx.Set("declaredResponse", c.Op != nil && r != nil && responseFor(c.Op.Op, r.Status) != nil)
		if score, _ := policy.CheckingHUOAV002(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{Pos: r.Pos, Message: fmt.Sprintf("status %d is not declared by %s (declared: %s)", r.Status, opLabel(*c.Op), strings.Join(statusKeys(c.Op.Op), ", ")), Advice: "declare the status in the operation's responses, or expect a declared status"})
	}
	return out
}
