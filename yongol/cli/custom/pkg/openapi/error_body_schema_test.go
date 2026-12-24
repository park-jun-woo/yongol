//ff:func feature=openapi type=test control=sequence
//ff:what errorBodySchema — application/json 스키마가 있으면 그것, 응답·내용·스키마가 없으면 nil
package openapi

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestErrorBodySchema(t *testing.T) {
	s := openapi3.NewObjectSchema().NewRef()
	with := &openapi3.ResponseRef{Value: openapi3.NewResponse().WithJSONSchemaRef(s)}
	if errorBodySchema(with) != s {
		t.Error("json schema")
	}
	for name, r := range map[string]*openapi3.ResponseRef{
		"nil":       nil,
		"no value":  {},
		"no body":   {Value: openapi3.NewResponse()},
		"no schema": {Value: openapi3.NewResponse().WithContent(openapi3.Content{"application/json": &openapi3.MediaType{}})},
		"other":     {Value: openapi3.NewResponse().WithContent(openapi3.NewContentWithSchemaRef(s, []string{"text/plain"}))},
	} {
		if errorBodySchema(r) != nil {
			t.Errorf("%s: want nil", name)
		}
	}
}
