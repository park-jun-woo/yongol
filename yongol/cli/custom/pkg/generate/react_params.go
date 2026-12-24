//ff:func feature=generate type=util control=iteration dimension=1
//ff:what reactParams — 경로 항목과 op의 경로·쿼리 매개변수(op가 같은 이름·자리를 덮어쓴다), 경로 항목 다음 op 순
package generate

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/park-jun-woo/stml/react"
)

// reactParams gives the path and query parameters of op: the path item's,
// then the operation's, an operation parameter replacing the path item's
// of the same name and location. Header and cookie parameters are left
// out: the client does not fill them.
func reactParams(item *openapi3.PathItem, op *openapi3.Operation) []react.Param {
	var out []react.Param
	at := map[[2]string]int{}
	for _, ref := range append(append(openapi3.Parameters{}, item.Parameters...), op.Parameters...) {
		p := ref.Value
		if p == nil || p.In != openapi3.ParameterInPath && p.In != openapi3.ParameterInQuery {
			continue
		}
		rp := react.Param{Name: p.Name, In: p.In, Required: p.Required, Type: paramType(p.Schema)}
		key := [2]string{p.Name, p.In}
		if i, ok := at[key]; ok {
			out[i] = rp
			continue
		}
		at[key] = len(out)
		out = append(out, rp)
	}
	return out
}
