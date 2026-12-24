//ff:func feature=openapi type=test control=sequence
//ff:what schemaRequires — 자기 required나 allOf 구성원의 required에 이름이 있으면 참
package openapi

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestSchemaRequires(t *testing.T) {
	base := &openapi3.Schema{Required: []string{"code"}}
	s := &openapi3.Schema{Required: []string{"error"}, AllOf: openapi3.SchemaRefs{nil, base.NewRef()}}
	if !schemaRequires(s, "error", 0) || !schemaRequires(s, "code", 0) {
		t.Error("own or allOf")
	}
	if schemaRequires(s, "details", 0) || schemaRequires(nil, "code", 0) || schemaRequires(s, "error", 33) {
		t.Error("missing")
	}
}
