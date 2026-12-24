//ff:func feature=openapi type=parser control=sequence
//ff:what isRefKey — 매핑의 i번째 노드가 값이 ref인 "$ref" 키인가
package openapi

import "gopkg.in/yaml.v3"

// isRefKey reports whether Content[i] of mapping n is a "$ref" key whose
// value is the scalar ref.
func isRefKey(n *yaml.Node, i int, ref string) bool {
	if n.Kind != yaml.MappingNode || i%2 != 0 || i+1 >= len(n.Content) {
		return false
	}
	k, v := n.Content[i], n.Content[i+1]
	return k.Value == "$ref" && v.Kind == yaml.ScalarNode && v.Value == ref
}
