//ff:func feature=stoa type=test control=sequence
//ff:what composedParts — allOf·oneOf·anyOf 순서, 풀리지 않은 부분은 nil
package stoa

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestComposedParts(t *testing.T) {
	a, b := openapi3.NewStringSchema(), openapi3.NewIntegerSchema()
	got := composedParts(&openapi3.Schema{AnyOf: openapi3.SchemaRefs{{Ref: "#/x"}}, OneOf: openapi3.SchemaRefs{{Value: b}}, AllOf: openapi3.SchemaRefs{{Value: a}}})
	if len(got) != 3 || got[0] != a || got[1] != b || got[2] != nil {
		t.Fatalf("%v", got)
	}
	if got := composedParts(openapi3.NewObjectSchema()); got != nil {
		t.Fatalf("none: %v", got)
	}
}
