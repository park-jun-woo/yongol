//ff:func feature=features type=parser control=iteration dimension=1
//ff:what unalias — 별칭 노드를 가리키는 노드로 푼다
package features

import "gopkg.in/yaml.v3"

// unalias follows alias nodes to the anchored node.
func unalias(n *yaml.Node) *yaml.Node {
	for n.Kind == yaml.AliasNode && n.Alias != nil {
		n = n.Alias
	}
	return n
}
