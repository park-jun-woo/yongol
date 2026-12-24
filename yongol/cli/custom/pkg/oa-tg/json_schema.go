//ff:func feature=oatg type=util control=sequence
//ff:what jsonSchema — 본문 내용의 application/json 스키마(없으면 nil)
package oatg

import "github.com/getkin/kin-openapi/openapi3"

// jsonSchema returns the schema of the application/json media type of c,
// nil when c has none or the schema is not resolved.
func jsonSchema(c openapi3.Content) *openapi3.Schema {
	mt := c.Get("application/json")
	if mt == nil || mt.Schema == nil {
		return nil
	}
	return mt.Schema.Value
}
