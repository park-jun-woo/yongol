//ff:func feature=huoa type=util control=sequence
//ff:what requestSchema — operation 요청 본문의 application/json 스키마(없으면 nil)
package huoa

import "github.com/getkin/kin-openapi/openapi3"

// requestSchema returns the application/json schema of op's request body,
// nil when op has no such body.
func requestSchema(op *openapi3.Operation) *openapi3.Schema {
	if op.RequestBody == nil || op.RequestBody.Value == nil {
		return nil
	}
	return jsonSchema(op.RequestBody.Value.Content)
}
