//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what transitionKeys — 자원 전이들의 (테이블, "A → B" 사안 이름) 키 집합
package tgmo

import "github.com/park-jun-woo/yongol/pkg/tangdown"

// transitionKeys returns transitionKey(table, "From → To") of every
// transition case ts lists.
func transitionKeys(ts []tangdown.Transition) map[string]bool {
	out := map[string]bool{}
	for _, t := range ts {
		out[transitionKey(t.Table, t.From+" → "+t.To)] = true
	}
	return out
}
