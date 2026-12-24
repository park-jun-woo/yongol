//ff:func feature=huoa type=util control=iteration dimension=1
//ff:what unknownKeys — JSON 객체 본문의 글자 키 중 속성 집합에 없는 것마다 발견 하나(키 위치)
package huoa

import (
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
	policy "github.com/park-jun-woo/yongol/pkg/hu-oa/internal/huoa"
	"github.com/park-jun-woo/yongol/pkg/hurl"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// unknownKeys returns a finding at each literal top-level key of body that
// props does not have; a key holding a placeholder is not judged. op
// names the operation in the message.
func unknownKeys(body *hurl.JSONValue, props map[string]*openapi3.SchemaRef, op string, closed bool, statusClass int) []finding {
	var out []finding
	for _, m := range body.Members {
		k, ok := templateText(m.Key)
		ctx := tangine.NewContext()
		ctx.Set("propertyFound", props[k] != nil)
		ctx.Set("statusClass", statusClass)
		ctx.Set("closed", closed)
		ctx.Set("literal", ok)
		if score, _ := policy.CheckingHUOAV003(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{Pos: m.Pos, Message: fmt.Sprintf("body key %q is not a property of the request schema of %s", k, op), Advice: "use a property the request schema declares, or declare the property in OpenAPI"})
	}
	return out
}
