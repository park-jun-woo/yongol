//ff:func feature=oatg type=test control=sequence
//ff:what successStatus — 가장 작은 정확한 2xx, 범위·default만 있거나 없으면 0
package oatg

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestSuccessStatus(t *testing.T) {
	ops := testOps(t)
	if successStatus(ops[1].Op) != 201 || successStatus(ops[3].Op) != 204 {
		t.Fatal("exact")
	}
	only := &openapi3.Operation{Responses: openapi3.NewResponses(openapi3.WithName("2XX", &openapi3.Response{}))}
	if successStatus(only) != 0 || successStatus(&openapi3.Operation{}) != 0 {
		t.Fatal("none")
	}
}
