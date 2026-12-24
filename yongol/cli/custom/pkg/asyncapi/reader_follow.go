//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what reader.follow — 문서 안 $ref를 끝까지 따라간 노드. 문서 밖을 가리키면 그 참조 노드, 풀리지 않거나 돌고 돌면 nil
package asyncapi

import (
	"strings"

	"gopkg.in/yaml.v3"
)

func (r *reader) follow(n *yaml.Node) *yaml.Node {
	seen := map[*yaml.Node]bool{}
	for n != nil && !seen[n] {
		seen[n] = true
		ref := find(n, "$ref").val
		if ref == nil || !strings.HasPrefix(text(ref), "#") {
			return n
		}
		tokens, ok := pointer(text(ref))
		if !ok {
			return nil
		}
		n = r.node(tokens)
	}
	return nil
}
