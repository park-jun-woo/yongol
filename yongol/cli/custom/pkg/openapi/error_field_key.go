//ff:type feature=openapi type=model
//ff:what errorFieldKey — OAV-007을 한 번만 내는 단위(오류 본문 스키마 하나의 필드 하나)
package openapi

import "github.com/getkin/kin-openapi/openapi3"

// errorFieldKey is one field of one error body schema: OAV-007 reports
// each once, however many responses share the schema.
type errorFieldKey struct {
	schema *openapi3.Schema
	field  string
}
