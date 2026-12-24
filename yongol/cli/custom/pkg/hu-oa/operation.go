//ff:type feature=huoa type=model
//ff:what operation — OpenAPI operation 하나(app, 메서드, 경로, operationId, 원본 operation, 실효 보안이 있는지)
package huoa

import "github.com/getkin/kin-openapi/openapi3"

// operation is one operation of one app's OpenAPI document, flattened.
// Protected is true when its effective security (its own security when
// written, even security: [], else the document's) is not empty: the
// generated server answers it 401 without a token. KeyHeaders are the headers of its
// API key schemes.
type operation struct {
	App        string
	Method     string
	Route      string
	ID         string
	Op         *openapi3.Operation
	Protected  bool
	KeyHeaders []string
}
