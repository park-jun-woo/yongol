//ff:func feature=ftoa type=rule control=iteration dimension=1
//ff:what FTOAV-001 — features op의 operationId가 app OpenAPI에 없다(위치: features op 키)
package ftoa

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/ft-oa/internal/ftoa"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// ftoav001OpNotInOpenAPI finds features ops whose operationId no
// operation of the app's OpenAPI document has. The op key is where it
// is reported: the catalog names the operation.
func ftoav001OpNotInOpenAPI(in *input) []finding {
	ids := map[string]bool{}
	for _, o := range in.Operations {
		ids[o.ID] = true
	}
	var out []finding
	for _, op := range in.Ops {
		ctx := tangine.NewContext()
		ctx.Set("operationID", op.ID)
		ctx.Set("apiFound", ids[op.ID])
		if score, _ := policy.CheckingFTOAV001(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{Pos: op.At, Message: fmt.Sprintf("features op %q has no OpenAPI operation with that operationId", op.ID), Advice: "Add an operation with operationId: " + op.ID + " to the OpenAPI document of its app, or rename or remove the op"})
	}
	return out
}
