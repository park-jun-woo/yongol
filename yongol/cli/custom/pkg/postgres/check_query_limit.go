//ff:func feature=postgres type=rule control=sequence
//ff:what checkQueryLimit — :many SELECT 쿼리에 LIMIT도 -- +no-pagination 표시도 없으면 진단한다(MOL-001, lint)
package postgres

import (
	policy "github.com/park-jun-woo/yongol/pkg/internal/schema"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// noPagination is the exemption marker of a :many query that returns all
// rows on purpose.
const noPagination = "+no-pagination"

// checkQueryLimit reports a :many query whose main statement is a SELECT
// without LIMIT (or FETCH FIRST) and that is not marked +no-pagination.
// DML ... RETURNING cannot have LIMIT and is not checked.
func checkQueryLimit(q schema.Query) []diagnostic.Diagnostic {
	ctx := tangine.NewContext()
	ctx.Set("command", string(q.Cmd))
	ctx.Set("kind", string(q.Stmt.Kind))
	ctx.Set("limit", q.Stmt.Limit)
	ctx.Set("noPagination", queryHasMarker(q, noPagination))
	if score, _ := policy.CheckingMOL001(ctx, nil); score <= 0 {
		return nil
	}
	return []diagnostic.Diagnostic{newDiagnostic(q.Pos, schema.CodeQueryNoLimit, "query "+q.Name+" is :many without LIMIT; add LIMIT or -- "+noPagination)}
}
