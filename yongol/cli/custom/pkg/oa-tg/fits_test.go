//ff:func feature=oatg type=test control=iteration dimension=1
//ff:what fits — 모름·null은 맞음, number는 정수도, 형 다르면 틀림, 형 있는 format은 리터럴 파싱·같은 format 입력만
package oatg

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestFits(t *testing.T) {
	typ := func(t, f string) *openapi3.Schema { return &openapi3.Schema{Type: &openapi3.Types{t}, Format: f} }
	cases := []struct {
		src  shape
		dst  *openapi3.Schema
		want bool
	}{
		{shape{}, typ("integer", ""), true},
		{shape{Type: "string"}, &openapi3.Schema{}, true},
		{shape{Type: "null"}, typ("integer", ""), true},
		{shape{Type: "integer"}, typ("number", ""), true},
		{shape{Type: "string"}, typ("number", ""), false},
		{shape{Type: "string", Literal: true, Value: "3"}, typ("integer", ""), false},
		{shape{Type: "string"}, typ("string", "email"), true},
		{shape{Type: "string", Literal: true, Value: "2026-01-02"}, typ("string", "date"), true},
		{shape{Type: "string", Literal: true, Value: "soon"}, typ("string", "date"), false},
		{shape{Type: "string", Format: "uuid"}, typ("string", "uuid"), true},
		{shape{Type: "string"}, typ("string", "uuid"), false},
	}
	for _, c := range cases {
		if got := fits(c.src, c.dst); got != c.want {
			t.Errorf("%+v → %+v: %v", c.src, c.dst, got)
		}
	}
}
