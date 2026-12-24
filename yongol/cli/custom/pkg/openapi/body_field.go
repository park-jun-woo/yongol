//ff:type feature=openapi type=model
//ff:what bodyField — 요청 본문 스키마 안의 property 하나(이름과 스키마)
package openapi

import "github.com/getkin/kin-openapi/openapi3"

// bodyField is one property found in a request body schema: its name and
// its schema.
type bodyField struct {
	name   string
	schema *openapi3.Schema
}
