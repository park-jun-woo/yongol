//ff:func feature=oatg type=util control=sequence
//ff:what statusKeys — operation responses의 키(상태·범위·default)를 정렬해 돌려준다
package oatg

import (
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// statusKeys returns the keys of op's responses (statuses, ranges,
// default) in sorted order; none when op has no responses.
func statusKeys(op *openapi3.Operation) []string {
	if op.Responses == nil {
		return nil
	}
	return slices.Sorted(maps.Keys(op.Responses.Map()))
}
