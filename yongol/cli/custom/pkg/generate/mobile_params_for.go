//ff:func feature=generate type=parser control=iteration dimension=1
//ff:what mobileParamsFor — 경로 항목 다음 operation 순의 매개변수(operation이 같은 이름·자리를 덮어쓴다). 보낼 수 없는 것은 필수면 오류, 선택이면 뺀다
package generate

import (
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// mobileParamsFor gives the parameters of op: the path item's, then the
// operation's, an operation parameter replacing the path item's of the same
// name and location. An optional parameter the app cannot send is left out;
// a required one is an error. OpenAPI gives the headers Accept,
// Content-Type and Authorization no meaning as parameters.
func mobileParamsFor(item *openapi3.PathItem, op *openapi3.Operation, pos diagnostic.Pos) ([]mobileParam, error) {
	var params []*openapi3.Parameter
	at := map[[2]string]int{}
	for _, ref := range slices.Concat(item.Parameters, op.Parameters) {
		if ref == nil || ref.Value == nil {
			continue
		}
		p := ref.Value
		key := [2]string{p.Name, p.In}
		if p.In == openapi3.ParameterInHeader {
			key[0] = strings.ToLower(p.Name)
		}
		if i, ok := at[key]; ok {
			params[i] = p
			continue
		}
		at[key] = len(params)
		params = append(params, p)
	}
	var out []mobileParam
	for _, p := range params {
		if p.In == openapi3.ParameterInHeader && slices.Contains([]string{"accept", "content-type", "authorization"}, strings.ToLower(p.Name)) {
			continue
		}
		typ, problem := mobileParamType(p)
		if problem != "" && p.Required {
			return nil, mobileRefused(pos, "%s: the required %s parameter %q %s", op.OperationID, p.In, p.Name, problem)
		}
		if problem == "" {
			out = append(out, mobileParam{Name: p.Name, In: p.In, Type: typ, Required: p.Required})
		}
	}
	return out, nil
}
