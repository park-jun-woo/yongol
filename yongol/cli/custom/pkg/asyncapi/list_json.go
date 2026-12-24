//ff:func feature=asyncapi type=parser control=iteration dimension=1
//ff:what listJSON — 목록 노드의 항목마다 conv를 돌려 JSON 배열로
package asyncapi

import "gopkg.in/yaml.v3"

func listJSON(n *yaml.Node, conv func(*yaml.Node) any) []any {
	out := make([]any, 0, len(n.Content))
	for _, item := range n.Content {
		out = append(out, conv(item))
	}
	return out
}
