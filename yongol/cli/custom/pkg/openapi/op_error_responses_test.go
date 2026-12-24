//ff:func feature=openapi type=test control=sequence
//ff:what opErrorResponses — 오류 상태 응답만 상태 키 차례로, operationId가 있으면 그 이름으로, 없으면 경로로 이름 짓는다
package openapi

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestOpErrorResponses(t *testing.T) {
	op := &openapi3.Operation{OperationID: "GetUser", Responses: openapi3.NewResponses(
		openapi3.WithStatus(200, &openapi3.ResponseRef{Value: openapi3.NewResponse()}),
		openapi3.WithStatus(500, &openapi3.ResponseRef{Value: openapi3.NewResponse()}),
		openapi3.WithStatus(404, &openapi3.ResponseRef{Value: openapi3.NewResponse()}),
		openapi3.WithName("default", openapi3.NewResponse()),
	)}
	got := opErrorResponses(op, "GET /users/{id}")
	if len(got) != 3 || got[0].key != "404" || got[1].key != "500" || got[2].key != "default" || got[0].label != "the 404 response of GetUser (GET /users/{id})" {
		t.Fatalf("%+v", got)
	}
	op.OperationID = ""
	if got := opErrorResponses(op, "GET /users/{id}"); got[0].label != "the 404 response of GET /users/{id}" {
		t.Errorf("no operationId: %+v", got[0])
	}
	if opErrorResponses(&openapi3.Operation{}, "GET /") != nil || opErrorResponses(nil, "GET /") != nil {
		t.Error("no responses")
	}
}
