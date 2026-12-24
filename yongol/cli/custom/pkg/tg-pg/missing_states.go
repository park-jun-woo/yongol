//ff:func feature=tgpg type=util control=iteration dimension=1
//ff:what missingStates — 전이의 from·to 중 허용 값 집합에 없는 것(from, to 순, 같으면 한 번)
package tgpg

import (
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	policy "github.com/park-jun-woo/yongol/pkg/tg-pg/internal/tgpg"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// missingStates returns the states of tr (from, then to; once when they
// are the same) that allowed does not hold.
func missingStates(tr tangdown.Transition, allowed map[string]bool, checkFound bool) []string {
	var out []string
	for i, s := range []string{tr.From, tr.To} {
		if i == 1 && s == tr.From {
			continue
		}
		ctx := tangine.NewContext()
		ctx.Set("state", s)
		ctx.Set("column", tr.Column)
		ctx.Set("allowedStates", sortedKeys(allowed))
		ctx.Set("checkFound", checkFound)
		if score, _ := policy.CheckingTGPGV002(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, s)
	}
	return out
}
