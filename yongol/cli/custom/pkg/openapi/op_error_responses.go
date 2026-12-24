//ff:func feature=openapi type=util control=iteration dimension=1
//ff:what opErrorResponses — operation 하나가 선언한 오류 응답(상태 키 이름 차례)
package openapi

import (
	"fmt"
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// opErrorResponses returns the error responses (isErrorStatus) op
// declares, by status key. route is "METHOD /path"; the response is named
// "the <key> response of <operationId> (<route>)", or of the route alone
// when op has no operationId.
func opErrorResponses(op *openapi3.Operation, route string) []errorResponse {
	if op == nil || op.Responses == nil {
		return nil
	}
	name := route
	if op.OperationID != "" {
		name = op.OperationID + " (" + route + ")"
	}
	var out []errorResponse
	rs := op.Responses.Map()
	for _, key := range slices.Sorted(maps.Keys(rs)) {
		if isErrorStatus(key) && rs[key] != nil {
			out = append(out, errorResponse{key: key, label: fmt.Sprintf("the %s response of %s", key, name), ref: rs[key]})
		}
	}
	return out
}
