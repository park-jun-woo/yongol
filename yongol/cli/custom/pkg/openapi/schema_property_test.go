//ff:func feature=openapi type=test control=sequence
//ff:what schemaProperty — 자기 property, 없으면 allOf 구성원의 것을 찾고, 어디에도 없으면 nil
package openapi

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestSchemaProperty(t *testing.T) {
	code := openapi3.NewStringSchema().NewRef()
	base := openapi3.NewObjectSchema().WithPropertyRef("code", code)
	s := openapi3.NewObjectSchema().WithProperty("error", openapi3.NewStringSchema())
	s.AllOf = openapi3.SchemaRefs{nil, base.NewRef()}
	if schemaProperty(s, "code", 0) != code {
		t.Error("allOf member")
	}
	if p := schemaProperty(s, "error", 0); p == nil || !p.Value.Type.Is("string") {
		t.Error("own")
	}
	if schemaProperty(s, "details", 0) != nil || schemaProperty(nil, "code", 0) != nil || schemaProperty(s, "code", 33) != nil {
		t.Error("missing")
	}
}
