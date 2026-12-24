//ff:func feature=openapi type=util control=iteration dimension=1
//ff:what collectBodyFields — 스키마의 property를 모으며 하위 스키마(property·items·구성원)로 내려간다
package openapi

import (
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// collectBodyFields appends the properties of the schema of ref to out
// and goes down into each property, the items and the allOf, oneOf and
// anyOf members. seen keeps each schema to one visit.
func collectBodyFields(ref *openapi3.SchemaRef, seen map[*openapi3.Schema]bool, out []bodyField) []bodyField {
	if ref == nil || ref.Value == nil || seen[ref.Value] {
		return out
	}
	s := ref.Value
	seen[s] = true
	for _, name := range slices.Sorted(maps.Keys(s.Properties)) {
		if p := s.Properties[name]; p != nil && p.Value != nil {
			out = append(out, bodyField{name: name, schema: p.Value})
		}
		out = collectBodyFields(s.Properties[name], seen, out)
	}
	out = collectBodyFields(s.Items, seen, out)
	for _, m := range slices.Concat(s.AllOf, s.OneOf, s.AnyOf) {
		out = collectBodyFields(m, seen, out)
	}
	return out
}
