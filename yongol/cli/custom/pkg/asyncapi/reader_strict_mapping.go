//ff:func feature=asyncapi type=parser control=iteration dimension=1
//ff:what reader.strictMapping — 맵 노드의 태그와 키(문자열, 한 번씩)를 보고 값으로 내려간다
package asyncapi

import "gopkg.in/yaml.v3"

func (r *reader) strictMapping(n *yaml.Node) {
	if n.Tag != "!!map" {
		r.report(CodeSyntax, n, "tag "+n.Tag+" has no JSON value", "")
	}
	seen := map[string]int{}
	for _, e := range entries(n) {
		r.strictKey(e.key, seen)
		r.strict(e.val)
	}
}
