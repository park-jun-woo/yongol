//ff:func feature=stoa type=rule control=iteration dimension=1
//ff:what STOAV-010 — data-fetch·data-action·data-logout이 같은 app OpenAPI 문서에 없는 operationId를 적었다
package stoa

import (
	policy "github.com/park-jun-woo/yongol/pkg/st-oa/internal/stoa"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// stoav010OpNotInOpenAPI reports every operationId of data-fetch,
// data-action or data-logout that is not an operation of the OpenAPI
// document of the same app.
func stoav010OpNotInOpenAPI(in *input) []finding {
	var out []finding
	for _, u := range in.Calls {
		_, ok := opOf(in, u)
		ctx := tangine.NewContext()
		ctx.Set("operationFound", ok)
		if score, _ := policy.CheckingSTOAV010(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{
			Pos:     u.Pos,
			Message: u.Attr + ` "` + u.Name + `": operation ` + u.Name + " is not in the OpenAPI document",
			Advice:  "Write the operationId of an operation of this app's OpenAPI document, or add the operation there.",
		})
	}
	return out
}
