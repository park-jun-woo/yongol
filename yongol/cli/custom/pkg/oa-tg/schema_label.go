//ff:func feature=oatg type=util control=sequence
//ff:what schemaLabel — 메시지에 쓰는 스키마 형(format이 있으면 함께)
package oatg

import "github.com/getkin/kin-openapi/openapi3"

// schemaLabel names the type of s in a message, with its format when it
// has one: "integer", "string (format date-time)".
func schemaLabel(s *openapi3.Schema) string {
	return shapeLabel(shape{Type: schemaType(s), Format: s.Format})
}
