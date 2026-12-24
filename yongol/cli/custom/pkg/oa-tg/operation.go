//ff:type feature=oatg type=model
//ff:what operation — OpenAPI operation 하나(app, 메서드, 경로, operationId, 원본 operation, 경로 항목)
package oatg

import "github.com/getkin/kin-openapi/openapi3"

// operation is one operation of one app's OpenAPI document, flattened,
// with the path item that holds it (for the path-level parameters).
type operation struct {
	App    string
	Method string
	Route  string
	ID     string
	Op     *openapi3.Operation
	Item   *openapi3.PathItem
}
