//ff:func feature=openapi type=test control=sequence
//ff:what operationSchemas — 요청 본문 다음 응답 본문(상태 키 차례), 본문·응답이 없으면 빈 목록
package openapi

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestOperationSchemas(t *testing.T) {
	req := openapi3.NewObjectSchema()
	res := openapi3.NewStringSchema()
	op := &openapi3.Operation{
		RequestBody: &openapi3.RequestBodyRef{Value: openapi3.NewRequestBody().WithJSONSchema(req)},
		Responses:   openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{Value: openapi3.NewResponse().WithJSONSchema(res)})),
	}
	got := operationSchemas(op)
	if len(got) != 2 || got[0].Value != req || got[1].Value != res {
		t.Errorf("got %v", got)
	}
	if got := operationSchemas(&openapi3.Operation{}); len(got) != 0 {
		t.Errorf("empty: %v", got)
	}
}
