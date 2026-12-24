//ff:func feature=oatg type=test control=iteration dimension=1
//ff:what schemaType — null 뺀 형 하나면 그 형, nil·형 없음·여럿이면 ""
package oatg

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestSchemaType(t *testing.T) {
	cases := []struct {
		s    *openapi3.Schema
		want string
	}{
		{nil, ""},
		{&openapi3.Schema{}, ""},
		{&openapi3.Schema{Type: &openapi3.Types{"integer"}}, "integer"},
		{&openapi3.Schema{Type: &openapi3.Types{"null", "string"}}, "string"},
		{&openapi3.Schema{Type: &openapi3.Types{"string", "integer"}}, ""},
	}
	for _, c := range cases {
		if got := schemaType(c.s); got != c.want {
			t.Errorf("%v: %q, want %q", c.s, got, c.want)
		}
	}
}
