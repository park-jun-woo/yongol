//ff:func feature=huoa type=util control=selection
//ff:what fieldPos — operation 필드(operationId 등)의 위치, 필드가 없으면 메서드 키 위치(원본 기록이 없으면 0)
package huoa

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// fieldPos is the position of field name in op (operationId, responses),
// or of op's method key when the field is not written. An op without a
// recorded origin gives the zero Pos. The column is kin-openapi's
// character count (openapi.PosOf).
func fieldPos(op *openapi3.Operation, name string) diagnostic.Pos {
	switch {
	case op.Origin == nil:
		return diagnostic.Pos{}
	case hasField(op.Origin, name):
		l := op.Origin.Fields.Get(name)
		return openapi.PosOf(&l)
	default:
		return openapi.PosOf(op.Origin.Key)
	}
}
