//ff:func feature=openapi type=util control=selection
//ff:what operationIDPos — operation의 operationId 키 위치(기록이 없으면 operation 키, 그것도 없으면 파일)
package openapi

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// operationIDPos is the position of op's operationId field, or of op's
// method key when kin-openapi recorded no field, or the file path alone.
// The column is kin-openapi's character count (PosOf).
func operationIDPos(path string, op *openapi3.Operation) diagnostic.Pos {
	if op.Origin == nil {
		return diagnostic.Pos{File: path}
	}
	if l, ok := op.Origin.Fields.Lookup("operationId"); ok {
		return PosOf(&l)
	}
	return originPos(path, op.Origin)
}
