//ff:func feature=openapi type=test control=sequence
//ff:what requiredWalker.visit — 같은 스키마는 한 번만 보고, items·additionalProperties 아래로도 내려간다
package openapi

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestRequiredWalkerVisit(t *testing.T) {
	str := openapi3.NewStringSchema().NewRef()
	item := &openapi3.Schema{Required: []string{"x"}, Properties: openapi3.Schemas{"y": str}}
	extra := &openapi3.Schema{Required: []string{"z"}, Properties: openapi3.Schemas{"y": str}}
	list := &openapi3.Schema{Items: item.NewRef(), AdditionalProperties: openapi3.AdditionalProperties{Schema: extra.NewRef()}}
	w := &requiredWalker{path: "a.yaml", seen: map[*openapi3.Schema]bool{}}
	w.visit(list.NewRef(), nil)
	w.visit(list.NewRef(), nil)
	w.visit(nil, nil)
	if len(w.diags) != 2 || w.diags[0].Code != CodeRequiredUndeclared {
		t.Errorf("got %v", w.diags)
	}
}
