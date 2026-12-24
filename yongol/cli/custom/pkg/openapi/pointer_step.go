//ff:func feature=openapi type=parser control=selection
//ff:what pointerStep — 노드에서 포인터 한 단계를 따라 (키 노드, 값 노드)를 준다
package openapi

import (
	"strconv"

	"gopkg.in/yaml.v3"
)

// pointerStep follows one JSON pointer segment from n. For a mapping it
// returns the key node and its value; for a sequence the item twice.
// A missing step gives (nil, nil).
func pointerStep(n *yaml.Node, seg string) (*yaml.Node, *yaml.Node) {
	switch n.Kind {
	case yaml.MappingNode:
		return mappingEntry(n, seg)
	case yaml.SequenceNode:
		i, err := strconv.Atoi(seg)
		if err != nil || i < 0 || i >= len(n.Content) {
			return nil, nil
		}
		return n.Content[i], n.Content[i]
	default:
		return nil, nil
	}
}
