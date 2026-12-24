//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what errorFieldProblem — 속성 없음은 스키마 자리, string 아님·required 아님은 속성 자리, required string이면 ""
package openapi

import (
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestErrorFieldProblem(t *testing.T) {
	so, po := &openapi3.Origin{}, &openapi3.Origin{}
	str := func() *openapi3.Schema { s := openapi3.NewStringSchema(); s.Origin = po; return s }
	for name, c := range map[string]struct {
		s      *openapi3.Schema
		want   string
		origin *openapi3.Origin
	}{
		"missing":      {&openapi3.Schema{Origin: so}, `declares no property "code"`, so},
		"not string":   {&openapi3.Schema{Origin: so, Required: []string{"code"}, Properties: openapi3.Schemas{"code": &openapi3.SchemaRef{Value: &openapi3.Schema{Type: &openapi3.Types{"integer"}, Origin: po}}}}, "not as type string", po},
		"nullable":     {&openapi3.Schema{Origin: so, Required: []string{"code"}, Properties: openapi3.Schemas{"code": &openapi3.SchemaRef{Value: &openapi3.Schema{Type: &openapi3.Types{"string", "null"}, Origin: po}}}}, "not as type string", po},
		"not required": {&openapi3.Schema{Origin: so, Properties: openapi3.Schemas{"code": str().NewRef()}}, "does not list it in required", po},
		"ok":           {&openapi3.Schema{Origin: so, Required: []string{"code"}, Properties: openapi3.Schemas{"code": str().NewRef()}}, "", nil},
	} {
		msg, origin := errorFieldProblem(c.s, "code")
		if (c.want == "") != (msg == "") || !strings.Contains(msg, c.want) || origin != c.origin {
			t.Errorf("%s: got %q %p, want %q %p", name, msg, origin, c.want, c.origin)
		}
	}
}
