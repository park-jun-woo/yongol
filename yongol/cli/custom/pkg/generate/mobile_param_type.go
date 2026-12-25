//ff:func feature=generate type=util control=sequence
//ff:what mobileParamType — 매개변수의 형(string·integer·number·boolean)과, 모바일이 보낼 수 없으면 그 이유
package generate

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// mobileParamType is the scalar type p is sent as, or why the app cannot
// send it: it knows path, query and header parameters of one scalar type in
// the default style.
func mobileParamType(p *openapi3.Parameter) (typ, problem string) {
	style, ok := map[string]string{openapi3.ParameterInPath: "simple", openapi3.ParameterInQuery: "form", openapi3.ParameterInHeader: "simple"}[p.In]
	if !ok {
		return "", "is not sent by mobile apps"
	}
	if p.Style != "" && p.Style != style {
		return "", "has the unsupported style " + p.Style
	}
	if p.Schema == nil || p.Schema.Value == nil {
		return "", "has no schema"
	}
	types := slices.DeleteFunc(slices.Clone(p.Schema.Value.Type.Slice()), func(t string) bool { return t == openapi3.TypeNull })
	if len(types) != 1 || !slices.Contains([]string{"string", "integer", "number", "boolean"}, types[0]) {
		return "", "is not of one type among string, integer, number and boolean"
	}
	return types[0], ""
}
