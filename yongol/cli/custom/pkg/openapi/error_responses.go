//ff:func feature=openapi type=util control=iteration dimension=2
//ff:what errorResponses — 문서의 operation마다 선언한 오류 응답(경로는 문서 차례, 메서드는 이름 차례)
package openapi

import (
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// errorResponses returns the error responses (isErrorStatus) every
// operation of t declares: paths in document order, methods sorted, and
// per operation the status keys sorted (opErrorResponses). A response
// that is a $ref is listed under each operation that uses it.
func errorResponses(t *openapi3.T) []errorResponse {
	var out []errorResponse
	for _, key := range pathKeys(t) {
		ops := t.Paths.Value(key).Operations()
		for _, m := range slices.Sorted(maps.Keys(ops)) {
			out = append(out, opErrorResponses(ops[m], m+" "+key)...)
		}
	}
	return out
}
