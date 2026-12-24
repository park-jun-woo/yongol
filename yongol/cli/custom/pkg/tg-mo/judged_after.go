//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what judgedAfter — 본문에서 at 뒤의 거절 가운데, at까지 조건으로 쓰이지 않은 사안이 키를 읽는 것이 있는가
package tgmo

import "github.com/park-jun-woo/yongol/pkg/tangdown"

// judgedAfter reports whether a rejection after body[at] is conditioned
// on a case that reads key (caseScope.judges from d). A case already used
// as a condition at or before body[at] does not count: tangdown judges a
// condition case once per execution, at its first use, so it was judged
// before the do wrote key.
func judgedAfter(cs caseScope, d *tangdown.Document, c call, key string) bool {
	used := conditionCases(c.Body[:c.At+1])
	for _, e := range c.Body[c.At+1:] {
		if !isReject(d.AST, e) || used[e.NodeAlias+"."+e.Node] {
			continue
		}
		if cs.judges(d, e.NodeAlias, e.Node, key, map[string]bool{}) {
			return true
		}
	}
	return false
}
