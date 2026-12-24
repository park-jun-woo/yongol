//ff:func feature=openapi type=util control=sequence
//ff:what errorBodySchema — 응답의 application/json 스키마($ref를 따라간 것, 없으면 nil)
package openapi

import "github.com/getkin/kin-openapi/openapi3"

// errorBodySchema returns the resolved application/json schema of the
// response r, nil when r, its content or the schema is missing.
func errorBodySchema(r *openapi3.ResponseRef) *openapi3.SchemaRef {
	if r == nil || r.Value == nil {
		return nil
	}
	mt := r.Value.Content.Get("application/json")
	if mt == nil || mt.Schema == nil || mt.Schema.Value == nil {
		return nil
	}
	return mt.Schema
}
