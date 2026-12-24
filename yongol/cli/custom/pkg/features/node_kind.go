//ff:func feature=features type=parser control=selection
//ff:what nodeKind — 진단에 쓸 노드 종류 이름(맵, 목록, 태그와 값이 있는 스칼라)
package features

import (
	"strconv"

	"gopkg.in/yaml.v3"
)

// nodeKind names a node for diagnostics.
func nodeKind(n *yaml.Node) string {
	switch n.Kind {
	case yaml.MappingNode:
		return "a mapping"
	case yaml.SequenceNode:
		return "a list"
	default:
		return n.Tag + " " + strconv.Quote(n.Value)
	}
}
