//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what missingRequired — 응답 스키마의 required 이름 가운데 응답 do 본문 키(fold 맞춤)가 없는 것마다 발견 하나
package oatg

import (
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
	policy "github.com/park-jun-woo/yongol/pkg/oa-tg/internal/oatg"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// missingRequired returns one finding per required property of s (allOf
// included) that no body key of a matches (fold), at a's response
// function.
func missingRequired(a answer, s *openapi3.Schema) []finding {
	var names []string
	for _, k := range a.Keys {
		names = append(names, fold(k.Name))
	}
	var out []finding
	for _, req := range requiredNames(s) {
		ctx := tangine.NewContext()
		ctx.Set("required", fold(req))
		ctx.Set("keys", names)
		ctx.Set("opaque", a.Opaque)
		if score, _ := policy.CheckingOATGV005(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{Pos: a.Pos,
			Message: fmt.Sprintf("response.%s leaves out %q, required by the %d response schema of %s", a.Func, req, a.Status, opLabel(*a.Op)),
			Advice:  "add the property to the response do, or drop it from the schema's required list"})
	}
	return out
}
