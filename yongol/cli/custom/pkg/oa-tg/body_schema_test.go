//ff:func feature=oatg type=test control=sequence
//ff:what bodySchema — JSON 본문 스키마, 없으면 폼 스키마, 본문이 없거나 다른 꼴이면 nil
package oatg

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestBodySchema(t *testing.T) {
	s := &openapi3.Schema{}
	body := func(c openapi3.Content) *openapi3.Operation {
		return &openapi3.Operation{RequestBody: &openapi3.RequestBodyRef{Value: &openapi3.RequestBody{Content: c}}}
	}
	if bodySchema(body(openapi3.NewContentWithJSONSchema(s))) != s {
		t.Fatal("json")
	}
	if bodySchema(body(openapi3.Content{"application/x-www-form-urlencoded": openapi3.NewMediaType().WithSchema(s)})) != s {
		t.Fatal("form")
	}
	if bodySchema(body(openapi3.Content{"multipart/form-data": openapi3.NewMediaType().WithSchema(s)})) != nil {
		t.Fatal("multipart")
	}
	if bodySchema(&openapi3.Operation{}) != nil || bodySchema(&openapi3.Operation{RequestBody: &openapi3.RequestBodyRef{}}) != nil {
		t.Fatal("no body")
	}
}
