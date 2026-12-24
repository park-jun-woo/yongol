//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what reader.target — 스키마의 $ref를 끝까지 따라간 노드(checkSchemaCycle을 통과해 끝이 있다)
package asyncapi

import "gopkg.in/yaml.v3"

func (r *reader) target(n *yaml.Node) *yaml.Node {
	for next := n; next != nil; next = r.component(n) {
		n = next
	}
	return n
}
