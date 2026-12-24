//ff:type feature=ftoa type=model
//ff:what operation — OpenAPI operation 하나(app, 메서드, 경로, operationId, 원본 operation, 실효 보안이 익명을 받는지)
package ftoa

import "github.com/getkin/kin-openapi/openapi3"

// operation is one operation of one app's OpenAPI document, flattened.
// Anonymous tells whether its effective security (the operation's, else
// the document's) is empty, the test the generator uses for a public op.
type operation struct {
	App       string
	Method    string
	Route     string
	ID        string
	Op        *openapi3.Operation
	Anonymous bool
}
