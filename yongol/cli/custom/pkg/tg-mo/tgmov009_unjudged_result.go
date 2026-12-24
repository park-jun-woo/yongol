//ff:func feature=tgmo type=rule control=iteration dimension=2
//ff:what TGMOV-009 — :one·:execrows yongol/model do의 결과를 뒤의 어떤 거절도 판정하지 않음(위치: 출력 키)
package tgmo

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/tg-mo/internal/tgmo"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// tgmov009UnjudgedResult finds model dos of a :one or :execrows query
// whose result no later rejection of the body judges (call.Judged): a
// missing row (nil) or no changed row (0) goes on as a success. A SELECT
// that always returns one row (alwaysOneRow) is not judged.
func tgmov009UnjudgedResult(in *input) []finding {
	var out []finding
	for _, d := range in.Docs {
		for _, c := range d.Calls {
			o, ok := resultOutput(c.Exec)
			if c.Query == nil {
				continue
			}
			ctx := tangine.NewContext()
			ctx.Set("judged", c.Judged)
			ctx.Set("outputBound", ok)
			ctx.Set("alwaysOneRow", alwaysOneRow(c.Query))
			ctx.Set("command", string(c.Query.Cmd))
			if score, _ := policy.CheckingTGMOV009(ctx, nil); score <= 0 {
				continue
			}
			out = append(out, finding{Pos: spanPos(d.Path, o.KeySpan, c.Exec.Line, c.Exec.Col), Message: fmt.Sprintf("no rejection after %s judges 맥락[%q], so query %s (:%s) finding or changing no row goes on as a success", funcName(c.Exec), o.Key, c.Query.Name, c.Query.Cmd), Advice: `Add a case whose rule reads the key (expression.IsNotEmpty; expression.IsGreaterThan with target 0 for :execrows) and reject after the do when it does not hold (` + "`사안` 이 아니면 {code: 404, message: …} 로 `error`.`Response` 한다)"})
		}
	}
	return out
}
