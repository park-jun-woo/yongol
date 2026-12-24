//ff:func feature=tgmo type=util control=iteration dimension=2
//ff:what judgedTables — 문서가 판정하는 자원 전이 사안의 테이블들(자기 사안과 do 조건에서 같은 폴더·자원 문서 사안을 따라)
package tgmo

import "github.com/park-jun-woo/yongol/pkg/tangdown"

// judgedTables returns the resource tables d judges a transition case of
// (keys, transitionKeys): starting from d's own cases and the conditions
// of its do statements, every case a checking node uses is followed
// through the documents of the same folder and, by the ".." alias, the
// resource documents (caseScope.reach), as tangdown's Document.reachedCases
// does.
func judgedTables(cs caseScope, d *tangdown.Document, keys map[string]bool) map[string]bool {
	seen, out := map[string]bool{}, map[string]bool{}
	for _, c := range d.AST.Cases {
		cs.reach(d, "", c.Name, keys, seen, out)
	}
	for _, body := range docBodies(d.AST) {
		for _, e := range body {
			if e.Node != "" {
				cs.reach(d, e.NodeAlias, e.Node, keys, seen, out)
			}
		}
	}
	return out
}
