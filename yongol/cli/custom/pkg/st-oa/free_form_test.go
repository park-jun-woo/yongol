//ff:func feature=stoa type=test control=iteration dimension=1
//ff:what freeForm — 속성·조합 없는 객체·무형, additionalProperties 허용은 자유, 속성 있는 닫힌 객체·스칼라는 아니다
package stoa

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestFreeForm(t *testing.T) {
	cases := []struct {
		name string
		s    *openapi3.Schema
		want bool
	}{
		{"empty object", openapi3.NewObjectSchema(), true},
		{"untyped", &openapi3.Schema{}, true},
		{"additional true", openapi3.NewObjectSchema().WithProperty("a", openapi3.NewStringSchema()).WithAnyAdditionalProperties(), true},
		{"additional schema", openapi3.NewObjectSchema().WithProperty("a", openapi3.NewStringSchema()).WithAdditionalProperties(openapi3.NewStringSchema()), true},
		{"closed", openapi3.NewObjectSchema().WithProperty("a", openapi3.NewStringSchema()), false},
		{"composed", openapi3.NewAllOfSchema(openapi3.NewObjectSchema()), false},
		{"scalar", openapi3.NewStringSchema(), false},
	}
	for _, c := range cases {
		if got := freeForm(c.s); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}
