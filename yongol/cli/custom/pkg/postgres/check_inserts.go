//ff:func feature=postgres type=rule control=iteration dimension=1
//ff:what checkInserts — 최상위 INSERT가 -- @sentinel이 아니면 PGV-007, @sentinel인데 ON CONFLICT DO NOTHING이 없으면 PGV-008
package postgres

import (
	policy "github.com/park-jun-woo/yongol/pkg/internal/schema"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkInserts reports every top-level INSERT into t that is not marked
// @sentinel (the DDL holds only sentinel rows), and every sentinel INSERT
// that does not skip conflicting rows (applying the DDL twice would fail).
func checkInserts(t *schema.Table) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for _, in := range t.Inserts {
		ctx := tangine.NewContext()
		ctx.Set("sentinel", in.Sentinel)
		if score, _ := policy.CheckingPGV007(ctx, nil); score > 0 {
			diags = append(diags, newDiagnostic(in.Pos, schema.CodeInsertNoSentinel, "INSERT into "+t.Name+" is not marked -- @sentinel; the DDL holds only sentinel rows"))
			continue
		}
		conflictCtx := tangine.NewContext()
		conflictCtx.Set("sentinel", in.Sentinel)
		conflictCtx.Set("ignoreConflicts", in.IgnoreConflicts)
		if score, _ := policy.CheckingPGV008(conflictCtx, nil); score > 0 {
			diags = append(diags, newDiagnostic(in.Pos, schema.CodeSentinelNoConflict, "@sentinel INSERT into "+t.Name+" has no ON CONFLICT DO NOTHING"))
		}
	}
	return diags
}
