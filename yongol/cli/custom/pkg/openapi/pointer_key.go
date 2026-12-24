//ff:func feature=openapi type=parser control=iteration dimension=1
//ff:what pointerKey — JSON 포인터가 가리키는 마지막 키(또는 항목) 노드를 찾는다(없으면 nil)
package openapi

import (
	"strings"

	"gopkg.in/yaml.v3"
)

// pointerKey follows a JSON pointer ("/a/b/0") from root and returns the
// node naming the last step: the mapping key, or the sequence item. It
// returns nil when root is nil or a step does not exist.
func pointerKey(root *yaml.Node, ptr string) *yaml.Node {
	var key *yaml.Node
	n := root
	for _, seg := range strings.Split(strings.TrimPrefix(ptr, "/"), "/") {
		if n == nil {
			return nil
		}
		seg = strings.NewReplacer("~1", "/", "~0", "~").Replace(seg)
		key, n = pointerStep(n, seg)
	}
	return key
}
