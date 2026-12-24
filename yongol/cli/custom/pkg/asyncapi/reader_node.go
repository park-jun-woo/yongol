//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what reader.node — JSON Pointer 토큰이 가리키는 값 노드. 없으면 nil
package asyncapi

import (
	"strconv"

	"gopkg.in/yaml.v3"
)

func (r *reader) node(tokens []string) *yaml.Node {
	n := r.root
	for _, t := range tokens {
		list := items(n)
		if list == nil {
			n = find(n, t).val
			continue
		}
		i, err := strconv.Atoi(t)
		if err != nil || i < 0 || i >= len(list) {
			return nil
		}
		n = list[i]
	}
	return n
}
