//ff:func feature=ftoa type=rule control=iteration dimension=1
//ff:what FTOAV-002 — OpenAPI operation의 operationId가 features op에 없다(operationId가 없는 operation 포함, 위치: operationId 또는 메서드 키)
package ftoa

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/ft-oa/internal/ftoa"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// ftoav002OperationNotInFeatures finds OpenAPI operations no features op
// names: their operationId is not an op of the catalog, or they have no
// operationId at all. The operationId (else the method key) is where it
// is reported.
func ftoav002OperationNotInFeatures(in *input) []finding {
	ids := make([]string, 0, len(in.Ops))
	for _, op := range in.Ops {
		if op.ID != "" {
			ids = append(ids, op.ID)
		}
	}
	var out []finding
	for _, o := range in.Operations {
		ctx := tangine.NewContext()
		ctx.Set("apiID", o.ID)
		ctx.Set("namedFeatureIDs", ids)
		if score, _ := policy.CheckingFTOAV002(ctx, nil); score <= 0 {
			continue
		}
		msg := fmt.Sprintf("OpenAPI operation %s has operationId %q, which is not an op in the features catalog", opLabel(o), o.ID)
		if o.ID == "" {
			msg = fmt.Sprintf("OpenAPI operation %s has no operationId, so no features op names it", opLabel(o))
		}
		if in.Unrouted[o.ID] {
			msg = fmt.Sprintf("OpenAPI operation %s has operationId %q, whose features op has no HTTP path; list the route in its path too", opLabel(o), o.ID)
		}
		out = append(out, finding{Pos: fieldPos(o.Op, "operationId"), Message: msg, Advice: "Add the op to a feature in the features catalog with the same operationId (op: Name), or remove the operation"})
	}
	return out
}
