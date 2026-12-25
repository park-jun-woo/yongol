//ff:func feature=generate type=parser control=sequence
//ff:what mobileOperationFor — operation 하나의 이름, 인증, 매개변수, 요청 본문, 응답을 읽는다(경로는 부르는 쪽이 채운다)
package generate

import (
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// mobileOperationFor reads op, the method operation of item, all but its
// Path. Errors point at the operation.
func mobileOperationFor(doc *openapi.Document, item *openapi3.PathItem, op *openapi3.Operation, method, mode string) (mobileHTTP, error) {
	h := mobileHTTP{ID: op.OperationID, Method: strings.ToUpper(method)}
	pos := diagnostic.Pos{File: doc.File}
	if op.Origin != nil && op.Origin.Key != nil {
		pos = openapi.PosOf(op.Origin.Key)
	}
	if h.ID == "" {
		return h, mobileRefused(pos, "the %s operation has no operationId", h.Method)
	}
	var err error
	if h.Bearer, err = mobileBearerFor(doc.T, op, mode, pos); err != nil {
		return h, err
	}
	if h.Params, err = mobileParamsFor(item, op, pos); err != nil {
		return h, err
	}
	if h.Request, h.Required, err = mobileRequestFor(op, h.Method, pos); err != nil {
		return h, err
	}
	h.Responses, err = mobileResponsesFor(op, pos)
	return h, err
}
