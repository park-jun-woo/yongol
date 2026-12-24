//ff:func feature=mopg type=util control=iteration dimension=2
//ff:what unknownResultColumns — 문장 하나의 결과 열 가운데 출처 DDL 테이블에 없는 열(출처를 모르면·WITH 멤버·DDL에 없는 테이블이면 건너뜀)
package mopg

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/mo-pg/internal/mopg"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// unknownResultColumns finds the plain result columns of st (a statement
// of q) whose source table, known from the statement alone, is a DDL
// table without that column. A source that is a WITH member or not in
// the DDL (MOPGV-001) is skipped.
func unknownResultColumns(db database, q schema.Query, st schema.QueryStmt) []finding {
	ctes := cteNames(q)
	var out []finding
	for _, c := range st.Columns {
		r, ok := columnSource(st, c)
		t := findTable(db.Tables, r)
		var columns []string
		if t != nil {
			for _, col := range t.Columns {
				columns = append(columns, col.Name)
			}
		}
		ctx := tangine.NewContext()
		ctx.Set("column", c.Column)
		ctx.Set("columns", columns)
		ctx.Set("cte", isCTERef(r, ctes))
		ctx.Set("resolvedSource", ok)
		ctx.Set("tableFound", t != nil)
		if score, _ := policy.CheckingMOPGV002(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{Pos: c.Pos, Message: fmt.Sprintf("query %s returns column %s of table %s, which has no such column", q.Name, c.Column, refKey(r)), Advice: "Name a column of " + refKey(r) + " or add the column to its DDL"})
	}
	return out
}
