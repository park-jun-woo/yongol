//ff:func feature=asyncapi type=parser control=selection
//ff:what toJSON — strict를 통과한 노드의 JSON 값
package asyncapi

import "gopkg.in/yaml.v3"

func toJSON(n *yaml.Node) any {
	switch n.Kind {
	case yaml.MappingNode:
		return mapJSON(n, toJSON)
	case yaml.SequenceNode:
		return listJSON(n, toJSON)
	default:
		v, _ := scalar(n) // strict reported the error
		return v
	}
}
