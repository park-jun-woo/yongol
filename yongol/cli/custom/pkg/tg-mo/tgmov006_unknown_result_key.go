//ff:func feature=tgmo type=rule control=iteration dimension=2
//ff:what TGMOV-006 — 모델 결과만 쓴 맥락 키 아래 결과에 없는 열을 읽는 경로(같은 문서, 위치: 경로 줄)
package tgmo

import (
	"fmt"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/tg-mo/internal/tgmo"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// tgmov006UnknownResultKey finds context paths 맥락[key][field] of a
// document where only model query results are written to key (keyShapes)
// and none of them has a column field.
func tgmov006UnknownResultKey(in *input) []finding {
	var out []finding
	for _, d := range in.Docs {
		shapes := keyShapes(d)
		for _, r := range d.Refs {
			if len(r.Steps) == 0 {
				continue
			}
			sh, found := shapes[r.Steps[0]]
			if !found {
				sh = &keyShape{}
			}
			var key string
			if len(r.Steps) > 1 {
				key = r.Steps[1]
			}
			ctx := tangine.NewContext()
			ctx.Set("key", key)
			ctx.Set("keys", sortedKeys(sh.Keys))
			ctx.Set("opaque", sh.Opaque)
			ctx.Set("shapeFound", found)
			ctx.Set("steps", len(r.Steps))
			if score, _ := policy.CheckingTGMOV006(ctx, nil); score <= 0 {
				continue
			}
			out = append(out, finding{Pos: r.Pos, Message: fmt.Sprintf("맥락[%q][%q] reads %s from the result of %s, which has no such column (%s)", r.Steps[0], r.Steps[1], r.Steps[1], strings.Join(sh.Queries, ", "), describeKeys(sh.Keys)), Advice: "Read a column the query returns, in kebab-case, or add it (or an AS alias) to the query's result"})
		}
	}
	return out
}
