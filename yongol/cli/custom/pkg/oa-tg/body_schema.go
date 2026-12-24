//ff:func feature=oatg type=util control=sequence
//ff:what bodySchema — 요청 본문의 application/json 스키마, 없으면 application/x-www-form-urlencoded 스키마(둘 다 없으면 nil)
package oatg

import "github.com/getkin/kin-openapi/openapi3"

// bodySchema returns the schema of op's request body the generated
// bridge decodes into fields: application/json, else
// application/x-www-form-urlencoded. Nil when op has no body or neither.
func bodySchema(op *openapi3.Operation) *openapi3.Schema {
	if op.RequestBody == nil || op.RequestBody.Value == nil {
		return nil
	}
	c := op.RequestBody.Value.Content
	if s := jsonSchema(c); s != nil {
		return s
	}
	if mt := c.Get("application/x-www-form-urlencoded"); mt != nil && mt.Schema != nil {
		return mt.Schema.Value
	}
	return nil
}
