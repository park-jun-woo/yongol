//ff:func feature=oapg type=rule control=iteration dimension=2
//ff:what OAPGL-001 — 엔티티를 돌려주는 성공 응답을 $ref 대신 인라인으로 적었으면 알린다(모양이 갈린 엔티티는 OAPGV-006이 맡는다; 구 XDO-12)
package oapg

import (
	policy "github.com/park-jun-woo/yongol/pkg/oa-pg/internal/oapg"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// oapgl001InlineResponse reports every success response that returns an
// entity (entityGroups) as an inline object instead of a $ref to the
// entity's schema, at the operationId. Entities returned in more than
// one shape are left to OAPGV-006.
func oapgl001InlineResponse(in *input) []finding {
	var out []finding
	for _, group := range entityGroups(in) {
		count := shapeCount(group)
		for _, r := range group {
			ctx := tangine.NewContext()
			ctx.Set("inline", r.Inline)
			ctx.Set("shapeCount", count)
			if score, _ := policy.CheckingOAPGL001(ctx, nil); score <= 0 {
				continue
			}
			out = append(out, finding{
				Pos:     opPos(r.Op),
				Message: "operation " + r.Op.ID + " returns entity " + r.Entity + " inline as " + r.Shape,
				Advice:  "answer with $ref: '#/components/schemas/" + r.Entity + "' so every operation shares one shape",
			})
		}
	}
	return out
}
