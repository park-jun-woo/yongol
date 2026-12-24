//ff:func feature=ftoa type=util control=selection
//ff:what fieldPos — OpenAPI operation의 필드(operationId·security) 위치, 적히지 않았으면 operation 키(메서드) 위치
package ftoa

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// fieldPos is the position of field name in op (operationId, security),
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
