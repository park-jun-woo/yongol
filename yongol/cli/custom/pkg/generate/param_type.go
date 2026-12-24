//ff:func feature=generate type=util control=iteration dimension=1
//ff:what paramType — 매개변수 스키마의 형 이름(null을 뺀 첫 형, 모르면 "")
package generate

import "github.com/getkin/kin-openapi/openapi3"

// paramType is the type name of a parameter schema: its first type other
// than null, "" when the schema or its type is not given.
func paramType(s *openapi3.SchemaRef) string {
	if s == nil || s.Value == nil {
		return ""
	}
	for _, t := range s.Value.Type.Slice() {
		if t != openapi3.TypeNull {
			return t
		}
	}
	return ""
}
