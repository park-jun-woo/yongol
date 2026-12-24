//ff:func feature=manifest type=parser control=sequence
//ff:what kindAt — 진단에 쓸 노드 종류. tls 블록 안(과 그 자리)의 스칼라는 태그만 적고 값은 싣지 않는다(붙여 넣은 개인 키일 수 있다)
package manifest

import (
	"strings"

	"gopkg.in/yaml.v3"
)

// kindAt is nodeKind of n at the key path path, without the value inside a
// tls block: like MFV-079, no diagnostic repeats what may be a private key.
func kindAt(n *yaml.Node, path string) string {
	tls := strings.HasPrefix(path+".", "backend.http.tls.") || strings.HasPrefix(path+".", "backend.ws.tls.")
	if tls && n.Kind == yaml.ScalarNode {
		return n.Tag
	}
	return nodeKind(n)
}
