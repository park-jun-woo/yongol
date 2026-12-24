//ff:func feature=oatg type=util control=selection
//ff:what rejectProblem — 거절 do의 code를 op가 선언하지 않았거나 그 응답에 application/json 본문 스키마가 없으면 그 설명(문제 없으면 "")
package oatg

import (
	"fmt"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/oa-tg/internal/oatg"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// rejectProblem says what is wrong with the status r rejects with, ""
// when nothing is: a code the operation declares no response for
// (responseFor), or a response without an application/json schema while
// the generated server answers every rejection with the JSON error body.
func rejectProblem(r reject) string {
	resp := responseFor(r.Op.Op, r.Code)
	ctx := tangine.NewContext()
	ctx.Set("declared", resp != nil)
	ctx.Set("hasJsonSchema", resp != nil && resp.Value != nil && jsonSchema(resp.Value.Content) != nil)
	if score, _ := policy.CheckingOATGV004(ctx, nil); score <= 0 {
		return ""
	}
	if resp == nil {
		return fmt.Sprintf("error code %d is not declared by %s (declared: %s)", r.Code, opLabel(*r.Op), strings.Join(statusKeys(r.Op.Op), ", "))
	}
	return fmt.Sprintf("error code %d is declared by %s without an application/json body schema, but the generated server answers it with the JSON error body {code, error}", r.Code, opLabel(*r.Op))
}
