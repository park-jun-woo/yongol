//ff:func feature=stoa type=util control=sequence
//ff:what freeForm — 아무 이름이나 받는 객체 스키마인가(속성·조합 없는 객체·무형, 또는 additionalProperties 허용)
package stoa

import "github.com/getkin/kin-openapi/openapi3"

// freeForm reports whether s accepts any property name: an object (or
// untyped) schema without properties and composition, or one whose
// additionalProperties is true or a schema. A scalar schema is not.
func freeForm(s *openapi3.Schema) bool {
	if !s.Type.IsEmpty() && !s.Type.Includes("object") {
		return false
	}
	open := s.AdditionalProperties.Schema != nil || (s.AdditionalProperties.Has != nil && *s.AdditionalProperties.Has)
	return open || len(s.Properties)+len(composedParts(s)) == 0
}
