//ff:func feature=openapi type=util control=sequence
//ff:what tokenTypePos — operation의 x-yongol-token-type 키 위치(기록이 없으면 operationId 위치)
package openapi

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// tokenTypePos is the position of op's x-yongol-token-type key, or of its
// operationId (operationIDPos) when kin-openapi recorded none.
func tokenTypePos(path string, op *openapi3.Operation) diagnostic.Pos {
	if op.Origin == nil {
		return operationIDPos(path, op)
	}
	if l, ok := op.Origin.Fields.Lookup(tokenTypeKey); ok {
		return PosOf(&l)
	}
	return operationIDPos(path, op)
}
