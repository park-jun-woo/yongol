//ff:func feature=tgmo type=rule control=iteration dimension=2
//ff:what TGMOV-005 — :exec 쿼리를 부르는 yongol/model do에 출력(위치: 첫 출력이 쓰는 맥락 키)
package tgmo

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/tg-mo/internal/tgmo"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// tgmov005ExecOutput finds model dos with outputs that call a :exec
// query: the generated do sets no result, so the outputs stay empty.
func tgmov005ExecOutput(in *input) []finding {
	var out []finding
	for _, d := range in.Docs {
		for _, c := range d.Calls {
			if c.Query == nil {
				continue
			}
			ctx := tangine.NewContext()
			ctx.Set("outputs", len(c.Exec.Outputs))
			ctx.Set("command", string(c.Query.Cmd))
			if score, _ := policy.CheckingTGMOV005(ctx, nil); score <= 0 {
				continue
			}

			o := c.Exec.Outputs[0]
			out = append(out, finding{Pos: spanPos(d.Path, o.KeySpan, c.Exec.Line, c.Exec.Col), Message: fmt.Sprintf("query %s is :exec and returns nothing, so %s writes nothing to 맥락[%q]", c.Query.Name, funcName(c.Exec), o.Key), Advice: "Drop the output, or make the query return rows (:one or :many with RETURNING) or a count (:execrows)"})
		}
	}
	return out
}
