//ff:func feature=stoa type=util control=iteration dimension=1
//ff:what missingFields — action이 보내지 않는 필수 본문 필드(블록 꼴은 이름이 없는 것, 맨 참조 꼴은 이벤트 스키마에 없는 것)
package stoa

import (
	"github.com/getkin/kin-openapi/openapi3"
	policy "github.com/park-jun-woo/yongol/pkg/st-oa/internal/stoa"
)

// missingFields lists the required fields of body that the data-in of u
// does not send: the object form misses the name, the bare form sends an
// event payload whose schema has no such property. An event payload of
// unknown or free-form shape is not judged.
func missingFields(in *input, u use, o operation, body *openapi3.Schema) []string {
	names := entryNames(u.El.In)
	ev := bareEvent(in, u)
	var out []string
	for _, name := range requiredNames(body) {
		_, v := property(ev, name)
		bare := u.El.In != nil && u.El.In.Whole != nil
		ctx := callContext(u, o, true)
		ctx.Set("bare", bare)
		ctx.Set("eventPropertyMissing", v == missing)
		ctx.Set("inputFound", u.El.In != nil)
		ctx.Set("fieldFound", names[name])
		if score, _ := policy.CheckingSTOAV015(ctx, nil); score > 0 {
			out = append(out, name)
		}
	}
	return out
}
