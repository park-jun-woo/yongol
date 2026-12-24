//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what entries — 맵 노드의 항목을 원문 순서로. 맵이 아니거나 nil이면 없음
package asyncapi

import "gopkg.in/yaml.v3"

func entries(n *yaml.Node) []entry {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	out := make([]entry, 0, len(n.Content)/2)
	for i := 0; i+1 < len(n.Content); i += 2 {
		out = append(out, entry{n.Content[i], n.Content[i+1]})
	}
	return out
}
