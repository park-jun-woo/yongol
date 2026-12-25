//ff:func feature=oatg type=test control=iteration dimension=1
//ff:what soleQuery — query 매개변수 하나면 참(경로 항목 것과 덮어쓴 것 포함), 헤더·경로·본문과 이름이 겹치거나 꼴만 같으면 거짓
package oatg

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestSoleQuery(t *testing.T) {
	q := func(name string) *openapi3.ParameterRef {
		return &openapi3.ParameterRef{Value: openapi3.NewQueryParameter(name)}
	}
	header := &openapi3.ParameterRef{Value: openapi3.NewHeaderParameter("page")}
	path := &openapi3.ParameterRef{Value: openapi3.NewPathParameter("page")}
	body := &openapi3.RequestBodyRef{Value: openapi3.NewRequestBody().WithJSONSchema(openapi3.NewObjectSchema().WithProperty("page", openapi3.NewStringSchema()))}
	for name, c := range map[string]struct {
		item, op openapi3.Parameters
		body     *openapi3.RequestBodyRef
		want     bool
	}{
		"operation":      {op: openapi3.Parameters{nil, {}, q("page")}, want: true},
		"path item":      {item: openapi3.Parameters{q("page")}, want: true},
		"override":       {item: openapi3.Parameters{q("page")}, op: openapi3.Parameters{q("page")}, want: true},
		"header":         {op: openapi3.Parameters{header}},
		"header too":     {item: openapi3.Parameters{header}, op: openapi3.Parameters{q("page")}},
		"path too":       {item: openapi3.Parameters{path}, op: openapi3.Parameters{q("page")}},
		"body too":       {op: openapi3.Parameters{q("page")}, body: body},
		"same fold too":  {op: openapi3.Parameters{q("page"), q("Page")}},
		"other spelling": {op: openapi3.Parameters{q("Page")}},
		"none":           {},
	} {
		o := operation{Op: &openapi3.Operation{Parameters: c.op, RequestBody: c.body}, Item: &openapi3.PathItem{Parameters: c.item}}
		if got := soleQuery(o, "page"); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}
