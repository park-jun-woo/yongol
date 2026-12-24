//ff:func feature=openapi type=util control=selection
//ff:what errorFieldProblem — 오류 본문 스키마의 필드(code·error)가 required string이 아니면 그 설명과 진단 자리 요소(문제 없으면 "")
package openapi

import (
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
	policy "github.com/park-jun-woo/yongol/pkg/openapi/internal/openapi"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// errorFieldProblem says what keeps the property name of the error body
// schema s from being a required string, "" when nothing does, and the
// origin to report it at: the schema when the property is missing, the
// property otherwise. Properties and required names of allOf members
// count (schemaProperty, schemaRequires).
func errorFieldProblem(s *openapi3.Schema, name string) (string, *openapi3.Origin) {
	p := schemaProperty(s, name, 0)
	var types []string
	if p != nil {
		types = p.Value.Type.Slice()
	}
	first := ""
	if len(types) > 0 {
		first = types[0]
	}
	ctx := tangine.NewContext()
	ctx.Set("firstType", first)
	ctx.Set("typeCount", len(types))
	ctx.Set("required", schemaRequires(s, name, 0))
	if score, _ := policy.CheckingOAV007(ctx, nil); score <= 0 {
		return "", nil
	}
	switch {
	case p == nil:
		return fmt.Sprintf("declares no property %q", name), s.Origin
	case !p.Value.Type.Is("string"):
		return fmt.Sprintf("declares the property %q, but not as type string", name), p.Value.Origin
	default:
		return fmt.Sprintf("declares the property %q, but does not list it in required", name), p.Value.Origin
	}
}
