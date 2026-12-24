//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what Document.CaseReads — 이 문서의 사안 하나가(필수, 노드 인자·근거, 노드가 쓰는 규칙의 인자·근거로) 키를 읽는가, 사안이 있는가
package tangdown

import "slices"

// CaseReads reports whether the case named name of d reads key — in a
// 필수다 line, in the arguments or grounds of a node, or in those of the
// tangdown:규칙 rule the node names — and whether d has that case at all.
// It does not follow a node judging another case (`n` 은 `X` 판정 쓰는):
// the caller resolves that case in its own document. tg-mo's TGMOV-009
// reads it.
func (d *Document) CaseReads(name, key string) (bool, bool) {
	index := ruleIndex(d.AST)
	for _, c := range d.AST.Cases {
		if c.Name != name {
			continue
		}
		var keys []string
		for _, q := range c.Requires {
			keys = append(keys, q.Field)
		}
		for _, n := range c.Nodes {
			keys = append(append(keys, argCtxRoots(n.Args)...), n.Grounds...)
			if r := index[n.Name]; r != nil {
				keys = append(append(keys, argCtxRoots(r.Args)...), r.Grounds...)
			}
		}
		return slices.Contains(keys, key), true
	}
	return false, false
}
