//ff:func feature=openapi type=parser control=iteration dimension=1
//ff:what mappingEntry — 매핑에서 이름이 key인 (키 노드, 값 노드)를 찾는다
package openapi

import "gopkg.in/yaml.v3"

// mappingEntry returns the key node and value node of the entry named key
// in mapping n, or (nil, nil).
func mappingEntry(n *yaml.Node, key string) (*yaml.Node, *yaml.Node) {
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i], n.Content[i+1]
		}
	}
	return nil, nil
}
