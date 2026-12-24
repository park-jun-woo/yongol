//ff:func feature=tgmo type=rule control=iteration dimension=2
//ff:what TGMOV-001 — yongol/model do가 어느 DB에도 없는 쿼리 이름을 부름(위치: 부른 함수)
package tgmo

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/tg-mo/internal/tgmo"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// tgmov001UnknownQuery finds do and undo statements on a yongol/model
// alias whose function is the name of no model query of any database.
func tgmov001UnknownQuery(in *input) []finding {
	var out []finding
	for _, d := range in.Docs {
		for _, c := range d.Calls {
			ctx := tangine.NewContext()
			ctx.Set("model", c.Model)
			ctx.Set("queryFound", c.Query != nil)
			if score, _ := policy.CheckingTGMOV001(ctx, nil); score <= 0 {
				continue
			}
			out = append(out, finding{Pos: funcPos(d.Path, c.Exec), Message: fmt.Sprintf("%s names no model query of any database", funcName(c.Exec)), Advice: "Call a query name written after -- name: in specs/dbs/<DB>/models, or add the query"})
		}
	}
	return out
}
