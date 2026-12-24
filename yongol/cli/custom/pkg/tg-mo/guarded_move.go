//ff:func feature=tgmo type=rule control=sequence
//ff:what guardedMove — 고정 도착 상태와 WHERE 출발 상태가 모두 선언 전이인지 확인한다
package tgmo

import (
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	pg "github.com/pganalyze/pg_query_go/v6"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func guardedMove(u *pg.UpdateStmt, table, col string, keys map[string]bool) bool {
	if u == nil || len(keys) == 0 {
		return false
	}
	var to string
	for _, t := range u.GetTargetList() {
		r := t.GetResTarget()
		if kebabName(r.GetName()) == col {
			to = r.GetVal().GetAConst().GetSval().GetSval()
		}
	}
	ctx := tangine.NewContext()
	ctx.Set("guarded", stateGuard(u.GetWhereClause(), table, col, to, keys))
	ctx.Set("target", to)
	ctx.Set("relations", len(u.GetFromClause()))
	score, _ := check.CheckingGuardedtransition(ctx, nil)
	return score > 0
}
