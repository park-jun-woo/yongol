//ff:func feature=openapi type=util control=iteration dimension=1
//ff:what requiredWalker.visit — 스키마 하나를 검사하고 하위 스키마로 내려간다(구성원에게는 감싼 스키마의 property를 넘긴다)
package openapi

import (
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// visit checks the schema of ref once, then goes down: properties, items,
// additionalProperties and not start afresh; allOf, oneOf and anyOf
// members inherit the property names of the schema they sit in, since a
// member's required may name a property declared beside it.
func (w *requiredWalker) visit(ref *openapi3.SchemaRef, inherited map[string]bool) {
	if ref == nil || ref.Value == nil || w.seen[ref.Value] {
		return
	}
	s := ref.Value
	w.seen[s] = true
	names := maps.Clone(inherited)
	if names == nil {
		names = map[string]bool{}
	}
	schemaPropertyNames(s, names, 0)
	w.check(s, names)
	for _, name := range slices.Sorted(maps.Keys(s.Properties)) {
		w.visit(s.Properties[name], nil)
	}
	w.visit(s.Items, nil)
	w.visit(s.AdditionalProperties.Schema, nil)
	w.visit(s.Not, nil)
	for _, m := range slices.Concat(s.AllOf, s.OneOf, s.AnyOf) {
		w.visit(m, names)
	}
}
