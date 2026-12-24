//ff:func feature=asyncapi type=util control=sequence
//ff:what reader.locate — 진단을 놓을 노드: 스칼라는 값, 맵·목록은 그것이 적힌 키(목록 항목이면 항목)
package asyncapi

import "gopkg.in/yaml.v3"

func (r *reader) locate(tokens []string) *yaml.Node {
	n := r.node(tokens)
	if len(tokens) == 0 || n.Kind == yaml.ScalarNode {
		return n
	}
	last := len(tokens) - 1
	return or(find(r.node(tokens[:last]), tokens[last]).key, n)
}
