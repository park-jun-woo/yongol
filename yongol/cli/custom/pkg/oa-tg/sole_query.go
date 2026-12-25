//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what soleQuery — 그 이름의 입력이 query 매개변수 하나뿐인지(operation이 덮은 경로 항목 매개변수는 하나로 세고, 맞춤 꼴이 같은 다른 입력이 있으면 거짓)
package oatg

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// soleQuery reports whether the only request input of o that matches name
// (fold) is a query parameter of exactly that name. A parameter of o that
// overrides one of the path item (same name and location) is one input; a
// path, header or cookie parameter or a body property of a matching name is
// another.
func soleQuery(o operation, name string) bool {
	refs := o.Op.Parameters
	if o.Item != nil {
		refs = slices.Concat(o.Item.Parameters, refs)
	}
	found := false
	for _, p := range refs {
		if p == nil || p.Value == nil || fold(p.Value.Name) != fold(name) {
			continue
		}
		if p.Value.In != openapi3.ParameterInQuery || p.Value.Name != name {
			return false
		}
		found = true
	}
	body := inputNames(operation{Op: &openapi3.Operation{RequestBody: o.Op.RequestBody}})
	return found && !slices.Contains(foldedNames(body), fold(name))
}
