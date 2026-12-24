//ff:type feature=stoa type=model
//ff:what operation — OpenAPI operation 하나(app, operationId, 메서드, 경로, 원본 operation과 경로 항목)
package stoa

import "github.com/getkin/kin-openapi/openapi3"

// operation is one operation of one app's OpenAPI document, flattened.
// Item is its path item, whose parameters apply to every method.
type operation struct {
	App    string
	ID     string
	Method string
	Route  string
	Op     *openapi3.Operation
	Item   *openapi3.PathItem
}
