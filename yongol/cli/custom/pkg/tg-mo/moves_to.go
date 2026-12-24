//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what movesTo — 판정한 전이들의 테이블 키 → 도착 상태(to)들
package tgmo

import (
	"slices"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

// movesTo maps each table of moves to the target states (To) of its
// judged transitions, each once, in order.
func movesTo(moves []tangdown.CheckRef) map[string][]string {
	out := map[string][]string{}
	for _, m := range moves {
		if !slices.Contains(out[m.Table], m.To) {
			out[m.Table] = append(out[m.Table], m.To)
		}
	}
	return out
}
