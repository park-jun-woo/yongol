//ff:func feature=stoa type=test control=sequence
//ff:what composedProperty — 한 부분이라도 있으면 found, 없고 알 수 없는 부분이 있으면 unknown, 아니면 missing
package stoa

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestComposedProperty(t *testing.T) {
	closed := openapi3.NewObjectSchema().WithProperty("name", openapi3.NewStringSchema())
	has := openapi3.NewObjectSchema().WithProperty("id", openapi3.NewIntegerSchema())
	if _, v := composedProperty(&openapi3.Schema{OneOf: openapi3.SchemaRefs{{Value: closed}, {Value: has}}}, "id"); v != found {
		t.Fatalf("found: %v", v)
	}
	if _, v := composedProperty(&openapi3.Schema{AnyOf: openapi3.SchemaRefs{{Value: closed}, {Ref: "#/x"}}}, "id"); v != unknown {
		t.Fatalf("unknown: %v", v)
	}
	if _, v := composedProperty(openapi3.NewAllOfSchema(closed), "id"); v != missing {
		t.Fatalf("missing: %v", v)
	}
	if _, v := composedProperty(openapi3.NewObjectSchema(), "id"); v != missing {
		t.Fatalf("no parts: %v", v)
	}
}
