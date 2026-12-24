//ff:func feature=stoa type=test control=sequence
//ff:what responseSchema — 본문 있는 첫 2xx 응답 스키마, 2xx 본문이 없으면 false
package stoa

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestResponseSchema(t *testing.T) {
	s := openapi3.NewObjectSchema()
	op := openapi3.NewOperation()
	op.AddResponse(200, openapi3.NewResponse().WithDescription("empty"))
	op.AddResponse(201, openapi3.NewResponse().WithJSONSchema(s))
	op.AddResponse(400, openapi3.NewResponse().WithJSONSchema(openapi3.NewStringSchema()))
	if got, ok := responseSchema(op); !ok || got != s {
		t.Fatalf("201: %v %v", got, ok)
	}
	bare := openapi3.NewOperation()
	bare.AddResponse(204, openapi3.NewResponse().WithDescription("no content"))
	bare.AddResponse(400, openapi3.NewResponse().WithJSONSchema(s))
	if got, ok := responseSchema(bare); ok || got != nil {
		t.Fatalf("no body: %v %v", got, ok)
	}
}
