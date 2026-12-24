//ff:func feature=mopg type=rule control=iteration dimension=2
//ff:what MOPGL-002 — 어느 모델 쿼리도 부르지 않는 DDL 테이블(@archived·@func-managed 면제, 위치: CREATE TABLE)
package mopg

import (
	"fmt"
	"maps"
	"slices"

	policy "github.com/park-jun-woo/yongol/pkg/mo-pg/internal/mopg"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// mopgl002UnusedTable finds DDL tables that no model query of their
// database names. Archived and function-managed tables are exempt. The
// CREATE TABLE is where it is reported: nothing on the query side names
// the table.
func mopgl002UnusedTable(in *input) []finding {
	var out []finding
	for _, db := range in.DBs {
		used := slices.Sorted(maps.Keys(usedTables(db)))
		for _, t := range db.Tables {
			ctx := tangine.NewContext()
			ctx.Set("table", tableKey(t))
			ctx.Set("usedTables", used)
			ctx.Set("archived", t.Archived)
			ctx.Set("funcManaged", t.FuncManaged)
			if score, _ := policy.CheckingMOPGL002(ctx, nil); score <= 0 {
				continue
			}
			out = append(out, finding{Pos: t.Pos, Message: fmt.Sprintf("table %s of database %s is named by no model query", tableKey(t), db.Name), Advice: "Add the queries that use it, drop it, or mark it -- @archived or -- @func-managed"})
		}
	}
	return out
}
