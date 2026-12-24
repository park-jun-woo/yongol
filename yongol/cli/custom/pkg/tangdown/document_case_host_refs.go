//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what Document.caseHostRefs — 사안 하나의 host 참조(사안 안 `쓰는` 노드 함수, 예전 꼴)
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// caseHostRefs collects the host references of one case: case-local node
// functions (`쓰는 일반 규칙이다`, legacy form). Cases hold no do
// statements any more.
func (d *Document) caseHostRefs(c ast.Case) []HostRef {
	var out []HostRef
	for _, n := range c.Nodes {
		if n.Using != nil {
			out = append(out, d.hostRef(*n.Using, HostRule, n.Line))
		}
	}
	return out
}
