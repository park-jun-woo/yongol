//ff:func feature=oapg type=util control=sequence
//ff:what jsonSchemaRef — 본문 내용의 application/json 스키마 참조(없으면 nil)
package oapg

import "github.com/getkin/kin-openapi/openapi3"

// jsonSchemaRef returns the schema reference of the application/json
// media type of c, nil when c has none or the schema is not resolved.
func jsonSchemaRef(c openapi3.Content) *openapi3.SchemaRef {
	mt := c.Get("application/json")
	if mt == nil || mt.Schema == nil || mt.Schema.Value == nil {
		return nil
	}
	return mt.Schema
}
