//ff:func feature=tgmo type=util control=iteration dimension=2
//ff:what caseScope.reach — 문서에서 쓴 사안을 판정 노드를 따라가며 닿는 자원 전이 사안의 테이블을 모음
package tgmo

import "github.com/park-jun-woo/yongol/pkg/tangdown"

// reach follows the case alias.name referenced from d: the document of
// its folder declaring it (caseDir; a case of another package is not
// followed), then every case its checking nodes use, from that document.
// When a resource document declares a transition case of keys
// (transitionKeys), its table is added to out. seen holds the cases
// already followed, so cases judging each other end.
func (cs caseScope) reach(d *tangdown.Document, alias, name string, keys, seen, out map[string]bool) {
	dir, ok := caseDir(d, alias)
	if !ok {
		return
	}
	for _, h := range cs[dir] {
		nodes := caseNodes(h, name)
		id := dir + "\x00" + name
		if nodes == nil || seen[id] {
			continue
		}
		seen[id] = true
		if h.Kind == tangdown.KindResource && keys[transitionKey(h.AST.Subject, name)] {
			out[h.AST.Subject] = true
		}
		for _, n := range nodes {
			if n.Checking != nil {
				cs.reach(h, n.Checking.Alias, n.Checking.Name, keys, seen, out)
			}
		}
	}
}
