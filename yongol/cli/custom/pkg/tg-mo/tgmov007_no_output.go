//ff:func feature=tgmo type=rule control=iteration dimension=2
//ff:what TGMOV-007 — 출력이 없는 yongol/model do(:exec·batch 제외, 위치: 부른 함수)
package tgmo

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/tg-mo/internal/tgmo"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// tgmov007NoOutput finds model dos without an output that call a query
// whose result the generated do writes: the result is dropped. :exec has
// no result (TGMOV-005), and the batch kinds write none.
func tgmov007NoOutput(in *input) []finding {
	var out []finding
	for _, d := range in.Docs {
		for _, c := range d.Calls {
			if c.Query == nil {
				continue
			}
			ctx := tangine.NewContext()
			ctx.Set("outputs", len(c.Exec.Outputs))
			ctx.Set("command", string(c.Query.Cmd))
			if score, _ := policy.CheckingTGMOV007(ctx, nil); score <= 0 {
				continue
			}
			out = append(out, finding{Pos: funcPos(d.Path, c.Exec), Message: fmt.Sprintf("%s writes the result of query %s (:%s) to no context key, so a missing row or an unchanged row goes unnoticed", funcName(c.Exec), c.Query.Name, c.Query.Cmd), Advice: `Write the result (해서 {result: 맥락["<key>"]} 에 쓴다) and reject after the do when it is empty`})
		}
	}
	return out
}
