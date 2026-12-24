//ff:func feature=asyncapi type=util control=sequence
//ff:what text — 문자열 스칼라의 값. 문자열이 아니거나 nil이면 빈 문자열
package asyncapi

import "gopkg.in/yaml.v3"

func text(n *yaml.Node) string {
	if n == nil || n.Kind != yaml.ScalarNode || n.Tag != "!!str" {
		return ""
	}
	return n.Value
}
