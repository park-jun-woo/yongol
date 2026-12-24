//ff:func feature=tgmo type=rule control=iteration dimension=2
//ff:what TGMOV-004 — 매개변수 하나인 쿼리를 인자 하나가 아닌 yongol/model do로 부름(쿼리를 모르면 건너뜀, 위치: 부른 함수)
package tgmo

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/tg-mo/internal/tgmo"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// tgmov004SingleParameter finds calls of a one-parameter query with no
// argument or more than one: the generated model do then fails with
// "takes one input". :copyfrom and batch queries, and unknown queries
// (TGMOV-001), are skipped.
func tgmov004SingleParameter(in *input) []finding {
	var out []finding
	for _, d := range in.Docs {
		for _, c := range d.Calls {
			if c.Query == nil {
				continue
			}
			ctx := tangine.NewContext()
			ctx.Set("arguments", len(c.Exec.Args))
			ctx.Set("parameters", len(namedParams(c.Query))+positionalParams(c.Query))
			ctx.Set("command", string(c.Query.Cmd))
			if score, _ := policy.CheckingTGMOV004(ctx, nil); score <= 0 {
				continue
			}
			out = append(out, finding{Pos: funcPos(d.Path, c.Exec), Message: fmt.Sprintf("query %s has one parameter, but %s passes %d arguments", c.Query.Name, funcName(c.Exec), len(c.Exec.Args)), Advice: "Pass exactly one argument, or add the other parameters to the query"})
		}
	}
	return out
}
