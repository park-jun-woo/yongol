//ff:func feature=tgmo type=util control=iteration dimension=2
//ff:what caseScope.judges — 문서에서 쓴 사안(과 그 사안이 판정하는 사안)이 키를 읽는가(찾지 못하면 읽는 것으로)
package tgmo

import "github.com/park-jun-woo/yongol/pkg/tangdown"

// judges reports whether the case alias.name referenced from d reads key
// (tangdown.Document.CaseReads), or a case one of its nodes judges (`n` 은
// `X` 판정 쓰는), followed from the document holding it. A case of
// another package, or one no document of its folder declares, cannot be
// read here and counts as reading key. seen holds the cases already
// followed, so cases judging each other end.
func (cs caseScope) judges(d *tangdown.Document, alias, name, key string, seen map[string]bool) bool {
	dir, ok := caseDir(d, alias)
	if !ok {
		return true
	}
	for _, h := range cs[dir] {
		reads, found := h.CaseReads(name, key)
		if !found {
			continue
		}
		id := dir + "\x00" + name
		if reads || seen[id] {
			return reads
		}
		seen[id] = true
		for _, n := range caseNodes(h, name) {
			if n.Checking != nil && cs.judges(h, n.Checking.Alias, n.Checking.Name, key, seen) {
				return true
			}
		}
		return false
	}
	return true
}
