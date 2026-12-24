//ff:func feature=oapg type=rule control=iteration dimension=2
//ff:what OAPGV-006 — 한 app에서 같은 엔티티를 돌려주는 성공 응답들의 모양($ref·인라인 키 모음)이 갈리면 진단한다(구 XDO-11)
package oapg

import (
	"slices"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/oa-pg/internal/oapg"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// oapgv006DivergentResponse reports, per app document and entity
// (entityGroups), success responses that return the entity in more than
// one shape. The finding is one per entity, at the operationId of the
// first operation by ID, and lists every operation with its shape.
func oapgv006DivergentResponse(in *input) []finding {
	var out []finding
	for _, group := range entityGroups(in) {
		ctx := tangine.NewContext()
		ctx.Set("shapeCount", shapeCount(group))
		if score, _ := policy.CheckingOAPGV006(ctx, nil); score <= 0 {
			continue
		}
		group = slices.SortedFunc(slices.Values(group), func(a, b entityResponse) int { return strings.Compare(a.Op.ID, b.Op.ID) })
		var list []string
		for _, r := range group {
			list = append(list, r.Op.ID+" = "+r.Shape)
		}
		out = append(out, finding{
			Pos:     opPos(group[0].Op),
			Message: "entity " + group[0].Entity + " is returned in different shapes: " + strings.Join(list, "; "),
			Advice:  "answer every operation that returns " + group[0].Entity + " with $ref: '#/components/schemas/" + group[0].Entity + "'",
		})
	}
	return out
}
