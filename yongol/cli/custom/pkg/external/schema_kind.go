//ff:func feature=external type=util control=selection
//ff:what schemaKind — 스키마의 JSON 종류(string, integer, number, boolean, array, object; 정할 수 없으면 any)
package external

import "github.com/getkin/kin-openapi/openapi3"

// schemaKind is the JSON kind of a schema: its one type other than null
// (string, integer, number, boolean, array, object), else object when it
// has properties, array when it has items, and any otherwise (no schema,
// several types, oneOf and the like).
func schemaKind(ref *openapi3.SchemaRef) string {
	if ref == nil || ref.Value == nil {
		return "any"
	}
	s := ref.Value
	var types []string
	if s.Type != nil {
		for _, t := range s.Type.Slice() {
			if t != openapi3.TypeNull {
				types = append(types, t)
			}
		}
	}
	switch {
	case len(types) == 1:
		return types[0]
	case len(types) == 0 && len(s.Properties) > 0:
		return "object"
	case len(types) == 0 && s.Items != nil:
		return "array"
	}
	return "any"
}
