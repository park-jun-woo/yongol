//ff:func feature=oatg type=test control=sequence
//ff:what paramNames — 경로 항목 매개변수가 먼저, withPath가 거짓이면 경로 매개변수를 빼고, 풀리지 않은 참조·경로 항목 없음도 견딘다
package oatg

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestParamNames(t *testing.T) {
	ops := testOps(t)
	if got := sprint(paramNames(ops[3], true)); got != "[id X-Request-Id]" {
		t.Fatalf("request: %s", got)
	}
	if got := sprint(paramNames(ops[3], false)); got != "[X-Request-Id]" {
		t.Fatalf("query: %s", got)
	}
	bare := operation{Op: &openapi3.Operation{Parameters: openapi3.Parameters{nil, {}, {Value: openapi3.NewQueryParameter("q")}}}}
	if got := sprint(paramNames(bare, false)); got != "[q]" {
		t.Fatalf("bare: %s", got)
	}
}
