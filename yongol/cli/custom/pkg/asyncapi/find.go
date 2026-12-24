//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what find — 맵 노드에서 키로 항목을 찾는다. 없으면 노드가 nil인 항목
package asyncapi

import "gopkg.in/yaml.v3"

func find(n *yaml.Node, key string) entry {
	for _, e := range entries(n) {
		if e.key.Value == key {
			return e
		}
	}
	return entry{}
}
