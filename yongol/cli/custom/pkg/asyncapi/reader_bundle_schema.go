//ff:func feature=asyncapi type=parser control=iteration dimension=1
//ff:what reader.bundleSchema — 스키마 노드 하나의 JSON. $ref를 만나면 가리키는 스키마를 definitions에 한 번 넣는다
package asyncapi

import "gopkg.in/yaml.v3"

func (r *reader) bundleSchema(n *yaml.Node, definitions map[string]any) any {
	if n.Kind == yaml.SequenceNode { // the names of dependencies
		return toJSON(n)
	}
	if n.Kind == yaml.ScalarNode {
		return toJSON(n)
	}
	if name, ok := refUnder(n, "components", "schemas"); ok {
		if _, done := definitions[name]; !done {
			definitions[name] = true // holds the place while a recursive schema is read
			definitions[name] = r.bundleSchema(r.component(n), definitions)
		}
		return map[string]any{"$ref": "#/definitions/" + name}
	}
	out := map[string]any{}
	for _, e := range entries(n) {
		out[e.key.Value] = r.bundleKeyword(e, definitions)
	}
	return out
}
