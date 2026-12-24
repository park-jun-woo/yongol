//ff:func feature=mopg type=util control=iteration dimension=2
//ff:what sensitiveStars — 쿼리 주 문장의 * 가운데 @sensitive 열이 있는 DDL 테이블을 덮는 것
package mopg

import (
	"fmt"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/mo-pg/internal/mopg"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// sensitiveStars finds, in the main statement of q, each star that
// expands a DDL table with @sensitive columns: one finding per star and
// table, at the star. WITH members and tables outside the DDL are
// skipped.
func sensitiveStars(db database, q schema.Query) []finding {
	ctes := cteNames(q)
	allowed := allowsSensitive(q)
	var out []finding
	for _, c := range q.Stmt.Columns {
		for _, r := range starRefs(q.Stmt, c) {
			t := findTable(db.Tables, r)
			var sensitive []string
			if t != nil {
				sensitive = sensitiveColumns(t)
			}
			ctx := tangine.NewContext()
			ctx.Set("star", c.Star)
			ctx.Set("allowSensitive", allowed)
			ctx.Set("cte", isCTERef(r, ctes))
			ctx.Set("tableFound", t != nil)
			ctx.Set("sensitiveCount", len(sensitive))
			if score, _ := policy.CheckingMOPGL001(ctx, nil); score <= 0 {
				continue
			}
			out = append(out, finding{Pos: c.Pos, Message: fmt.Sprintf("query %s returns %s, which takes in the @sensitive columns of %s: %s", q.Name, c.Expr, refKey(r), strings.Join(sensitive, ", ")), Advice: "List the needed columns instead, or add a comment line -- +allow-sensitive under the name comment if the row never leaves the server"})
		}
	}
	return out
}
