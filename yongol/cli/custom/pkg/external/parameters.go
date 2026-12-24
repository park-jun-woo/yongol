//ff:func feature=external type=generator control=iteration dimension=1
//ff:what parameters — 경로 항목과 operation의 path·query·header·cookie 매개변수를 입력으로(operation 쪽이 같은 이름·자리를 덮는다)
package external

import (
	"github.com/getkin/kin-openapi/openapi3"
)

// parameters makes the inputs of the parameters of the path item and of
// the operation, in document order; an operation parameter replaces the
// path item one of the same name and place. The headers Accept,
// Content-Type and Authorization are left out: the client sets them. It is
// an error when a parameter name gives no kebab-case input name.
func parameters(item *openapi3.PathItem, op *openapi3.Operation) ([]param, error) {
	var list []*openapi3.Parameter
	index := map[string]int{}
	for _, refs := range []openapi3.Parameters{item.Parameters, op.Parameters} {
		for _, ref := range refs {
			p := ref.Value
			if p == nil || clientHeader(p) {
				continue
			}
			key := p.In + " " + p.Name
			if i, ok := index[key]; ok {
				list[i] = p
				continue
			}
			index[key] = len(list)
			list = append(list, p)
		}
	}
	out := make([]param, 0, len(list))
	for _, p := range list {
		input, err := kebabInput(p.Name)
		if err != nil {
			return nil, err
		}
		kind := schemaKind(parameterSchema(p))
		out = append(out, param{Input: input, In: p.In, Key: p.Name, Kind: kind, Type: usageType(kind), Required: p.Required || p.In == "path"})
	}
	return out, nil
}
