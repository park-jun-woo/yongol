//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what caseAt.refs — 사안의 판정 노드가 쓰는 다른 사안의 색인 열쇠들
package tangdown

// refs returns the case index keys of the cases the checking nodes of
// the case use (Document.caseRefKey); nodes of other packages are left
// out.
func (c caseAt) refs() []string {
	var out []string
	for _, n := range c.Case.Nodes {
		if n.Checking == nil {
			continue
		}
		if k, ok := c.Doc.caseRefKey(n.Checking.Alias, n.Checking.Name); ok {
			out = append(out, k)
		}
	}
	return out
}
