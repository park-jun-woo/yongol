//ff:func feature=external type=generator control=iteration dimension=2
//ff:what securityParams — operation 보안(없으면 문서 보안)의 스킴마다 <스킴>-env 입력 하나(선택), 스킴 이름순
package external

import (
	"fmt"
	"sort"

	"github.com/getkin/kin-openapi/openapi3"
)

// securityParams makes one optional input per security scheme the
// operation may use (its security, else the document's; every
// alternative), schemes sorted: <scheme>-env, the NAME of the environment
// variable holding the secret, placed as securityIn says. A scheme the
// client cannot send is left out. It is an error when a scheme is not in
// components or its name gives no input name.
func securityParams(doc *openapi3.T, op *openapi3.Operation) ([]param, error) {
	reqs := doc.Security
	if op.Security != nil {
		reqs = *op.Security
	}
	seen := map[string]bool{}
	var names []string
	for _, req := range reqs {
		for name := range req {
			if !seen[name] {
				seen[name] = true
				names = append(names, name)
			}
		}
	}
	sort.Strings(names)
	var out []param
	for _, name := range names {
		var ref *openapi3.SecuritySchemeRef
		if doc.Components != nil {
			ref = doc.Components.SecuritySchemes[name]
		}
		if ref == nil || ref.Value == nil {
			return nil, fmt.Errorf("security scheme %q is not in components", name)
		}
		in, key := securityIn(ref.Value)
		if in == "" {
			continue
		}
		input, err := kebabInput(name)
		if err != nil {
			return nil, err
		}
		out = append(out, param{Input: input + "-env", In: in, Key: key, Kind: "string", Type: "string"})
	}
	return out, nil
}
