//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what unknownKeys — 응답 do의 본문 키 가운데 응답 스키마 속성(fold 맞춤)이 아닌 것마다 발견 하나
package oatg

import (
	"fmt"
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	policy "github.com/park-jun-woo/yongol/pkg/oa-tg/internal/oatg"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// unknownKeys returns one finding per body key of a that matches (fold)
// no name of props, the properties of the response schema a answers with.
func unknownKeys(a answer, props map[string]*openapi3.SchemaRef) []finding {
	names := slices.Sorted(maps.Keys(props))
	keys := foldedNames(names)
	var out []finding
	for _, k := range a.Keys {
		ctx := tangine.NewContext()
		ctx.Set("key", fold(k.Name))
		ctx.Set("properties", keys)
		ctx.Set("closed", len(props) > 0)
		if score, _ := policy.CheckingOATGV002(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{Pos: k.Pos,
			Message: fmt.Sprintf("response key %q is not a property of the %d response schema of %s", k.Name, a.Status, opLabel(*a.Op)),
			Advice:  fmt.Sprintf("the schema has %v", names)})
	}
	return out
}
