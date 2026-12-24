//ff:type feature=asyncapi type=parser
//ff:what entry — YAML 맵의 키 노드와 값 노드 한 쌍
package asyncapi

import "gopkg.in/yaml.v3"

type entry struct {
	key *yaml.Node
	val *yaml.Node
}
