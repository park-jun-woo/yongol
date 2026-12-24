//ff:func feature=stoa type=test control=sequence
//ff:what requestSchema — 요청 본문 스키마, 본문이 없으면 false
package stoa

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestRequestSchema(t *testing.T) {
	s := openapi3.NewObjectSchema()
	op := openapi3.NewOperation()
	op.RequestBody = &openapi3.RequestBodyRef{Value: openapi3.NewRequestBody().WithJSONSchema(s)}
	if got, ok := requestSchema(op); !ok || got != s {
		t.Fatalf("body: %v %v", got, ok)
	}
	if got, ok := requestSchema(openapi3.NewOperation()); ok || got != nil {
		t.Fatalf("no body: %v %v", got, ok)
	}
}
