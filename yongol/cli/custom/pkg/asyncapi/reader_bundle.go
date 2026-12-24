//ff:func feature=asyncapi type=parser control=sequence
//ff:what reader.bundle — 스키마를 스스로 완결된 JSON으로: 쓰인 components.schemas를 definitions로 옮기고 $ref를 그리로 돌린다
package asyncapi

import (
	"encoding/json"

	"gopkg.in/yaml.v3"
)

func (r *reader) bundle(root *yaml.Node) json.RawMessage {
	definitions := map[string]any{}
	schema := r.bundleSchema(root, definitions)
	if m, ok := schema.(map[string]any); ok && len(definitions) > 0 {
		m["definitions"] = definitions
	}
	return encode(schema)
}
