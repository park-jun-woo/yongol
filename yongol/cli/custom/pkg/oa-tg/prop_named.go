//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what propNamed — 속성 표에서 이름(fold 맞춤)이 같은 속성의 스키마(없으면 nil)
package oatg

import (
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// propNamed returns the schema of the property of props whose name
// matches name (fold), the first in name order; nil when none does or its
// reference is not resolved.
func propNamed(props map[string]*openapi3.SchemaRef, name string) *openapi3.Schema {
	for _, n := range slices.Sorted(maps.Keys(props)) {
		if fold(n) == fold(name) && props[n] != nil {
			return props[n].Value
		}
	}
	return nil
}
