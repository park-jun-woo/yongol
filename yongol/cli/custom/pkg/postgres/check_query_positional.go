//ff:func feature=postgres type=rule control=iteration dimension=1
//ff:what checkQueryPositional — 쿼리가 위치 매개변수($N)를 쓰면 출현마다 진단한다(MOV-006)
package postgres

import (
	policy "github.com/park-jun-woo/yongol/pkg/internal/schema"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkQueryPositional reports every $N parameter of q: a positional
// parameter has no name, so the TANGDOWN call's arguments and the generated
// method's fields cannot be matched by name (the cross checks skip such a
// query).
func checkQueryPositional(q schema.Query) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for _, p := range q.Params {
		ctx := tangine.NewContext()
		ctx.Set("style", string(p.Style))
		if score, _ := policy.CheckingMOV006(ctx, nil); score <= 0 {
			continue
		}
		diags = append(diags, newDiagnostic(p.Pos, schema.CodeQueryPositional, "query "+q.Name+" uses the positional parameter "+p.Text+"; name it (@name, or sqlc.arg(name) where @name cannot stand)"))
	}
	return diags
}
