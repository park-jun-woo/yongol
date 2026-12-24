//ff:func feature=openapi type=rule control=iteration dimension=1
//ff:what requiredWalker.check — required 이름마다 property 이름 집합에 없으면 그 항목 자리에 OAV-005
package openapi

import (
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
	policy "github.com/park-jun-woo/yongol/pkg/openapi/internal/openapi"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// check reports each required name of s that names is missing, at the
// required item itself when recorded. A schema with no property at all
// (its own, its allOf members' or the enclosing schema's) is a bare
// constraint fragment and is not checked.
func (w *requiredWalker) check(s *openapi3.Schema, names map[string]bool) {
	var items []openapi3.Location
	if s.Origin != nil {
		items = s.Origin.Sequences["required"]
	}
	for i, name := range s.Required {
		ctx := tangine.NewContext()
		ctx.Set("name", name)
		ctx.Set("properties", names)
		if score, _ := policy.CheckingOAV005(ctx, nil); score <= 0 {
			continue
		}
		pos := originPos(w.path, s.Origin)
		if i < len(items) {
			pos = PosOf(&items[i])
		}
		w.diags = append(w.diags, diagnostic.Diagnostic{
			Pos: pos, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: CodeRequiredUndeclared,
			Message: fmt.Sprintf("required names %q, but the schema declares no property %q", name, name),
			Advice:  fmt.Sprintf("Declare %q under properties, or take it out of required (check the spelling)", name),
		})
	}
}
