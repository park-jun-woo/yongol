//ff:func feature=oatg type=util control=sequence
//ff:what schemaShape — 요청 입력 스키마가 생성 다리를 지나 맥락에 쓰이는 값 꼴(형 하나와 문자열 format, 파일 binary는 모름)
package oatg

import "github.com/getkin/kin-openapi/openapi3"

// schemaShape returns the shape of a request input of schema s once
// oapi-codegen decodes it and convert.Plain flattens it: its one non-null
// type and, for a string, its format. A string of format binary (a file)
// is not traced.
func schemaShape(s *openapi3.Schema) shape {
	t := schemaType(s)
	if t != openapi3.TypeString {
		return shape{Type: t}
	}
	if s.Format == "binary" {
		return shape{}
	}
	return shape{Type: t, Format: s.Format}
}
