//ff:func feature=oatg type=util control=selection
//ff:what answerProblem — 응답 do의 상태가 op에 선언돼 있지 않거나 JSON 본문을 보내는데 선언 응답에 JSON이 없으면 그 설명(문제 없으면 "")
package oatg

import (
	"fmt"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/oa-tg/internal/oatg"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// answerProblem says what is wrong with the status a answers with, ""
// when nothing is: a JSON answer whose operation declares no 2xx status,
// a status the operation does not declare (responseFor), or a JSON body
// where the declared response has no application/json content.
func answerProblem(a answer) string {
	r := responseFor(a.Op.Op, a.Status)
	ctx := tangine.NewContext()
	ctx.Set("declared", r != nil)
	ctx.Set("status", a.Status)
	ctx.Set("function", a.Func)
	ctx.Set("hasJson", r != nil && r.Value != nil && r.Value.Content.Get("application/json") != nil)
	if score, _ := policy.CheckingOATGV003(ctx, nil); score <= 0 {
		return ""
	}
	switch {
	case a.Status == 0:
		return fmt.Sprintf("response.JSON answers the success status, but %s declares no 2xx status", opLabel(*a.Op))
	case r == nil:
		return fmt.Sprintf("response.%s answers %d, which %s does not declare (declared: %s)", a.Func, a.Status, opLabel(*a.Op), strings.Join(statusKeys(a.Op.Op), ", "))
	default:
		return fmt.Sprintf("response.%s sends a JSON body, but the %d response of %s declares no application/json content", a.Func, a.Status, opLabel(*a.Op))
	}
}
