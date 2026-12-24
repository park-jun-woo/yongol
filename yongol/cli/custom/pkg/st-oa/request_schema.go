//ff:func feature=stoa type=util control=sequence
//ff:what requestSchema — operation의 요청 본문 스키마, 요청 본문이 없으면 false
package stoa

import "github.com/getkin/kin-openapi/openapi3"

// requestSchema returns the schema of op's request body. It is false when
// op has no request body; a body without a schema gives a nil schema
// (unknown).
func requestSchema(op *openapi3.Operation) (*openapi3.Schema, bool) {
	if op.RequestBody == nil || op.RequestBody.Value == nil {
		return nil, false
	}
	return mediaSchema(op.RequestBody.Value.Content), true
}
