//ff:func feature=huoa type=util control=sequence
//ff:what bodyRequired — operation 요청 본문이 required: true이면 참
package huoa

import "github.com/getkin/kin-openapi/openapi3"

// bodyRequired reports whether op declares a request body with required:
// true.
func bodyRequired(op *openapi3.Operation) bool {
	return op.RequestBody != nil && op.RequestBody.Value != nil && op.RequestBody.Value.Required
}
