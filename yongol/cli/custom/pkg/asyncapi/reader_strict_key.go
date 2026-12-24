//ff:func feature=asyncapi type=parser control=selection
//ff:what reader.strictKey — 맵 키 하나: 병합 키·별칭은 AAP-005, 문자열이 아니면 AAP-002, 두 번째면 AAP-004
package asyncapi

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

func (r *reader) strictKey(k *yaml.Node, seen map[string]int) {
	first, repeated := seen[k.Value]
	switch {
	case k.Tag == "!!merge" || k.Kind == yaml.AliasNode:
		r.report(CodeMergeKey, k, "merge keys and aliases are not supported", "Write the keys out, or share the definition through components and $ref")
	case k.Kind != yaml.ScalarNode || k.Tag != "!!str":
		r.report(CodeSyntax, k, fmt.Sprintf("key %q must be a string", k.Value), "Quote the key")
	case repeated:
		r.report(CodeDuplicateKey, k, fmt.Sprintf("duplicate key %q (first at line %d)", k.Value, first), "")
	default:
		seen[k.Value] = k.Line
	}
}
