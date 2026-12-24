//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what toStrings — 문자열 하나 또는 문자열 목록 노드를 목록으로. nil이면 nil
package asyncapi

import "gopkg.in/yaml.v3"

func toStrings(n *yaml.Node) []string {
	if s := text(n); s != "" {
		return []string{s}
	}
	var out []string
	for _, item := range items(n) {
		out = append(out, text(item))
	}
	return out
}
