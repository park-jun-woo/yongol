//ff:func feature=asyncapi type=util control=sequence
//ff:what or — 첫 노드가 nil이면 둘째 노드(적히지 않은 키의 진단을 부모에 놓을 때)
package asyncapi

import "gopkg.in/yaml.v3"

func or(n, fallback *yaml.Node) *yaml.Node {
	if n == nil {
		return fallback
	}
	return n
}
