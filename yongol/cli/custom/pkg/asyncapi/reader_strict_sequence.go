//ff:func feature=asyncapi type=parser control=iteration dimension=1
//ff:what reader.strictSequence — 목록 노드의 태그와 항목들을 본다
package asyncapi

import "gopkg.in/yaml.v3"

func (r *reader) strictSequence(n *yaml.Node) {
	if n.Tag != "!!seq" {
		r.report(CodeSyntax, n, "tag "+n.Tag+" has no JSON value", "")
	}
	for _, item := range n.Content {
		r.strict(item)
	}
}
