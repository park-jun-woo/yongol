//ff:func feature=tgmo type=test control=sequence
//ff:what bodySchema — 본문 없으면 nil, application/json 먼저, 없으면 form-urlencoded, 둘 다 없거나 스키마 없으면 nil
package tgmo

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestBodySchema(t *testing.T) {
	jsonS := &openapi3.Schema{Type: &openapi3.Types{"object"}}
	formS := &openapi3.Schema{Type: &openapi3.Types{"array"}}
	textS := &openapi3.Schema{Type: &openapi3.Types{"string"}}
	op := func(c openapi3.Content) *openapi3.Operation {
		return &openapi3.Operation{RequestBody: &openapi3.RequestBodyRef{Value: &openapi3.RequestBody{Content: c}}}
	}
	if got := bodySchema(&openapi3.Operation{}); got != nil {
		t.Fatalf("no body: %v", got)
	}
	if got := bodySchema(&openapi3.Operation{RequestBody: &openapi3.RequestBodyRef{}}); got != nil {
		t.Fatalf("nil body value: %v", got)
	}
	both := openapi3.Content{
		"application/x-www-form-urlencoded": {Schema: &openapi3.SchemaRef{Value: formS}},
		"application/json":                  {Schema: &openapi3.SchemaRef{Value: jsonS}},
	}
	if got := bodySchema(op(both)); got != jsonS {
		t.Fatalf("json first: %v", got)
	}
	form := openapi3.Content{
		"text/plain":                        {Schema: &openapi3.SchemaRef{Value: textS}},
		"application/x-www-form-urlencoded": {Schema: &openapi3.SchemaRef{Value: formS}},
	}
	if got := bodySchema(op(form)); got != formS {
		t.Fatalf("form: %v", got)
	}
	noSchema := openapi3.Content{
		"application/json":                  {},
		"application/x-www-form-urlencoded": {Schema: &openapi3.SchemaRef{Value: formS}},
	}
	if got := bodySchema(op(noSchema)); got != formS {
		t.Fatalf("json without schema: %v", got)
	}
	if got := bodySchema(op(openapi3.Content{"text/plain": {Schema: &openapi3.SchemaRef{Value: textS}}})); got != nil {
		t.Fatalf("other mime: %v", got)
	}
}
