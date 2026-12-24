//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what nodeOf — 노드에 붙은 Spec(node)을 꺼낸다
package manifest

import "github.com/tangine/tangine/go/pkg/tangine"

// nodeOf returns the node Spec attached to a graph node (zero when absent).
func nodeOf(backing tangine.Backing) node {
	for _, s := range backing {
		if n, ok := s.(node); ok {
			return n
		}
	}
	return node{}
}
