//ff:func feature=postgres type=rule control=sequence
//ff:what checkQueryExecRows — :exec 쿼리의 주 문장이 SELECT이거나 RETURNING이 있으면 진단한다(MOV-004)
package postgres

import (
	policy "github.com/park-jun-woo/yongol/pkg/internal/schema"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkQueryExecRows reports an :exec query whose main statement returns
// rows that :exec throws away: a SELECT, or INSERT / UPDATE / DELETE
// with RETURNING. INSERT ... SELECT returns nothing and passes.
func checkQueryExecRows(q schema.Query) []diagnostic.Diagnostic {
	ctx := tangine.NewContext()
	ctx.Set("command", string(q.Cmd))
	ctx.Set("kind", string(q.Stmt.Kind))
	ctx.Set("columns", len(q.Stmt.Columns))
	if score, _ := policy.CheckingMOV004(ctx, nil); score <= 0 {
		return nil
	}
	what := "has RETURNING"
	if q.Stmt.Kind == schema.StmtSelect {
		what = "is a SELECT"
	}
	return []diagnostic.Diagnostic{newDiagnostic(q.Pos, schema.CodeQueryExecRows, "query "+q.Name+" is :exec but "+what+"; :exec returns no rows")}
}
