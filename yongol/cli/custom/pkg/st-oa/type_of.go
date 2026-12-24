//ff:func feature=stoa type=util control=iteration dimension=1
//ff:what typeOf — OpenAPI 스키마의 형(type 목록, null·nullable, 형 없이 속성만 있으면 object, 배열 항목). 모르면 nil
package stoa

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// typeOf reads the type of s: its type list ("null" becomes Nullable),
// object for an untyped schema with properties, and the item type of an
// array. nil when s is nil or says no type (a composition, an empty
// schema).
func typeOf(s *openapi3.Schema) *vtype {
	if s == nil {
		return nil
	}
	t := &vtype{Nullable: s.Nullable}
	for _, k := range s.Type.Slice() {
		if k == openapi3.TypeNull {
			t.Nullable = true
			continue
		}
		t.Kinds = append(t.Kinds, k)
	}
	if len(t.Kinds) == 0 && len(s.Properties) > 0 {
		t.Kinds = []string{openapi3.TypeObject}
	}
	if len(t.Kinds) == 0 {
		return nil
	}
	if slices.Contains(t.Kinds, openapi3.TypeArray) && s.Items != nil {
		t.Item = typeOf(s.Items.Value)
	}
	return t
}
