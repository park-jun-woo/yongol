//ff:func feature=stoa type=test control=iteration dimension=1
//ff:what property — 직접 속성, 조합 부분(배열 항목은 내려가지 않아 없음), 자유 객체·nil은 알 수 없음, 그 밖은 없음
package stoa

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestProperty(t *testing.T) {
	id := openapi3.NewIntegerSchema()
	obj := openapi3.NewObjectSchema().WithProperty("id", id)
	cases := []struct {
		name string
		s    *openapi3.Schema
		want verdict
	}{
		{"direct", obj, found},
		{"array items", openapi3.NewArraySchema().WithItems(obj), missing},
		{"allOf", openapi3.NewAllOfSchema(openapi3.NewObjectSchema(), obj), found},
		{"nil", nil, unknown},
		{"free object", openapi3.NewObjectSchema(), unknown},
		{"closed object", openapi3.NewObjectSchema().WithProperty("name", openapi3.NewStringSchema()), missing},
		{"scalar", openapi3.NewStringSchema(), missing},
		{"unresolved property", &openapi3.Schema{Properties: openapi3.Schemas{"id": {Ref: "#/x"}}}, unknown},
	}
	for _, c := range cases {
		if _, v := property(c.s, "id"); v != c.want {
			t.Errorf("%s: %v, want %v", c.name, v, c.want)
		}
	}
	if got, _ := property(obj, "id"); got != id {
		t.Fatalf("schema: %v", got)
	}
}
