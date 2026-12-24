//ff:func feature=asyncapi type=parser control=selection
//ff:what reader.strict — JSON으로 옮길 수 없는 YAML(별칭, 모르는 태그, .nan 등)을 노드마다 진단한다
package asyncapi

import "gopkg.in/yaml.v3"

// strict accepts only the YAML that has one JSON reading, as the AsyncAPI
// format section asks: no aliases, no tags outside the JSON ruleset.
func (r *reader) strict(n *yaml.Node) {
	if n == nil {
		return
	}
	switch n.Kind {
	case yaml.AliasNode:
		r.report(CodeMergeKey, n, "alias *"+n.Value+" is not supported", "Share definitions through components and $ref")
	case yaml.MappingNode:
		r.strictMapping(n)
	case yaml.SequenceNode:
		r.strictSequence(n)
	default:
		if _, err := scalar(n); err != nil {
			r.report(CodeSyntax, n, err.Error(), "")
		}
	}
}
