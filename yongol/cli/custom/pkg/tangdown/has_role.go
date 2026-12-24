//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what hasRole — 사안에 그 역할의 노드가 있는가
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// hasRole reports whether c registers a node with role.
func hasRole(c ast.Case, role ast.Role) bool {
	for _, n := range c.Nodes {
		if n.Role == role {
			return true
		}
	}
	return false
}
