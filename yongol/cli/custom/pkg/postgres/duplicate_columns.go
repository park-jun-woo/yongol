//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what duplicateColumns — 같은 이름으로 두 번 정의한 열을 진단한다
package postgres

import (
	policy "github.com/park-jun-woo/yongol/pkg/internal/schema"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// duplicateColumns reports every column whose name an earlier column of
// t already uses.
func duplicateColumns(t *schema.Table) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	seen := map[string]bool{}
	for _, c := range t.Columns {
		ctx := tangine.NewContext()
		ctx.Set("columnDefined", seen[c.Name])
		if score, _ := policy.CheckingPGV004(ctx, nil); score > 0 {
			diags = append(diags, newDiagnostic(c.Pos, schema.CodeDuplicateColumn, "column "+c.Name+" is already defined in table "+t.Name))
		}
		seen[c.Name] = true
	}
	return diags
}
