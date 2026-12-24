//ff:func feature=oatg type=test control=sequence
//ff:what allProps — 자기 속성과 allOf(중첩 포함) 속성을 합치고, nil은 빈 표
package oatg

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestAllProps(t *testing.T) {
	leaf := &openapi3.Schema{Properties: openapi3.Schemas{"c": {}}}
	mid := &openapi3.Schema{Properties: openapi3.Schemas{"b": {}}, AllOf: openapi3.SchemaRefs{{Value: leaf}, nil}}
	s := &openapi3.Schema{Properties: openapi3.Schemas{"a": {}}, AllOf: openapi3.SchemaRefs{{Value: mid}}}
	got := allProps(s)
	if len(got) != 3 || got["a"] == nil || got["b"] == nil || got["c"] == nil {
		t.Fatalf("%v", got)
	}
	if len(allProps(nil)) != 0 {
		t.Error("nil")
	}
}
