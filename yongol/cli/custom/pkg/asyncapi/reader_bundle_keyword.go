//ff:func feature=asyncapi type=parser control=selection
//ff:what reader.bundleKeyword — 키워드 값의 JSON. 스키마가 든 자리만 bundleSchema로 내려가고 데이터는 그대로
package asyncapi

import "gopkg.in/yaml.v3"

func (r *reader) bundleKeyword(e entry, definitions map[string]any) any {
	schema := func(n *yaml.Node) any { return r.bundleSchema(n, definitions) }
	kind := schemaKeywords[e.key.Value]
	switch {
	case kind == mapKeyword:
		return mapJSON(e.val, schema)
	case kind == schemaKeyword && e.val.Kind == yaml.SequenceNode:
		return listJSON(e.val, schema)
	case kind == schemaKeyword:
		return schema(e.val)
	default:
		return toJSON(e.val)
	}
}
