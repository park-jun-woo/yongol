//ff:func feature=asyncapi type=util control=sequence
//ff:what items — 목록 노드의 항목들. 목록이 아니거나 nil이면 없음
package asyncapi

import "gopkg.in/yaml.v3"

func items(n *yaml.Node) []*yaml.Node {
	if n == nil || n.Kind != yaml.SequenceNode {
		return nil
	}
	return n.Content
}
