//ff:func feature=oatg type=test control=sequence
//ff:what bodyNames — 객체 본문은 속성, 객체가 아닌 본문은 body, 본문 없음은 닫힌 빈 집합, 다른 꼴·열린 스키마는 열림
package oatg

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestBodyNames(t *testing.T) {
	ops := testOps(t)
	if names, ok := bodyNames(ops[1].Op); !ok || sprint(names) != "[body_text title]" {
		t.Fatalf("object: %v %v", names, ok)
	}
	if names, ok := bodyNames(ops[3].Op); !ok || sprint(names) != "[body]" {
		t.Fatalf("array: %v %v", names, ok)
	}
	if names, ok := bodyNames(ops[0].Op); !ok || names != nil {
		t.Fatalf("none: %v %v", names, ok)
	}
	multipart := &openapi3.Operation{RequestBody: &openapi3.RequestBodyRef{Value: &openapi3.RequestBody{Content: openapi3.Content{"multipart/form-data": openapi3.NewMediaType()}}}}
	if _, ok := bodyNames(multipart); ok {
		t.Fatal("multipart")
	}
	open := &openapi3.Operation{RequestBody: &openapi3.RequestBodyRef{Value: &openapi3.RequestBody{Content: openapi3.NewContentWithJSONSchema(schemaOf(t, `{"type": "object"}`))}}}
	if _, ok := bodyNames(open); ok {
		t.Fatal("open object")
	}
}
