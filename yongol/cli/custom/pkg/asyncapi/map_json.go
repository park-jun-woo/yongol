//ff:func feature=asyncapi type=parser control=iteration dimension=1
//ff:what mapJSON — 맵 노드의 값마다 conv를 돌려 JSON 객체로
package asyncapi

import "gopkg.in/yaml.v3"

func mapJSON(n *yaml.Node, conv func(*yaml.Node) any) map[string]any {
	out := map[string]any{}
	for _, e := range entries(n) {
		out[e.key.Value] = conv(e.val)
	}
	return out
}
