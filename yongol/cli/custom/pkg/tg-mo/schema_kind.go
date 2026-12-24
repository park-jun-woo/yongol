//ff:func feature=tgmo type=util control=selection
//ff:what schemaKind — OpenAPI 스키마가 생성 다리를 지나 맥락에 쓰이는 값 꼴(null 뺀 형이 하나일 때만, format binary는 모름)
package tgmo

import "github.com/getkin/kin-openapi/openapi3"

// schemaKind returns the value kind of a field of schema s once
// oapi-codegen decodes it and convert.Plain flattens it: its one non-null
// type (integer → int64). A string of format binary (a file) and a
// schema with no type or several are valueUnknown.
func schemaKind(s *openapi3.Schema) valueKind {
	if s == nil || s.Type == nil {
		return valueUnknown
	}
	types := nonNullTypes(s.Type)
	if len(types) != 1 {
		return valueUnknown
	}
	switch types[0] {
	case openapi3.TypeInteger:
		return valueInteger
	case openapi3.TypeNumber:
		return valueNumber
	case openapi3.TypeBoolean:
		return valueBool
	case openapi3.TypeArray:
		return valueArray
	case openapi3.TypeObject:
		return valueObject
	case openapi3.TypeString:
		if s.Format == "binary" {
			return valueUnknown
		}
		return valueString
	default:
		return valueUnknown
	}
}
