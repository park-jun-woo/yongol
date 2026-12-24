//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what caseNode — 사안 안 이름으로 노드를 찾는다
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// caseNode returns the node of c registered under name.
func caseNode(c *ast.Case, name string) (*ast.Node, bool) {
	for i := range c.Nodes {
		if c.Nodes[i].Name == name {
			return &c.Nodes[i], true
		}
	}
	return nil, false
}
