//ff:func feature=postgres type=rule control=sequence
//ff:what checkQueryWhere — 쿼리의 주 문장이 WHERE 없는 UPDATE·DELETE면 진단한다(MOV-002)
package postgres

import (
	policy "github.com/park-jun-woo/yongol/pkg/internal/schema"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkQueryWhere reports q when its main statement is an UPDATE or
// DELETE without WHERE: it would change every row of the table.
func checkQueryWhere(q schema.Query) []diagnostic.Diagnostic {
	kind := q.Stmt.Kind
	ctx := tangine.NewContext()
	ctx.Set("kind", string(kind))
	ctx.Set("where", q.Stmt.Where)
	if score, _ := policy.CheckingMOV002(ctx, nil); score <= 0 {
		return nil
	}
	return []diagnostic.Diagnostic{newDiagnostic(q.Pos, schema.CodeQueryNoWhere, "query "+q.Name+": "+string(kind)+" has no WHERE and changes every row")}
}
