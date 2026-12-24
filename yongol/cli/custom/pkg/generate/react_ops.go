//ff:func feature=generate type=util control=iteration dimension=2
//ff:what reactOps — OpenAPI 문서의 op마다 React 클라이언트가 부르는 법(메서드, 경로, 경로·쿼리 매개변수, 요청 본문 필드, 공개 여부)
package generate

import (
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/park-jun-woo/stml/react"
)

// reactOps maps every operationId of doc to how the generated client calls
// it: the upper-case method, the path template, the path and query
// parameters (reactParams), whether it has a request body and that body's
// top-level fields (bodyFields), and whether its effective security is
// empty (publicOps: security: [] or no document security).
func reactOps(doc *openapi3.T) map[string]react.Op {
	public := map[string]bool{}
	for _, id := range publicOps(doc) {
		public[id] = true
	}
	ops := map[string]react.Op{}
	for route, item := range doc.Paths.Map() {
		for method, op := range item.Operations() {
			if op.OperationID == "" {
				continue
			}
			fields, body := bodyFields(op)
			ops[op.OperationID] = react.Op{Method: strings.ToUpper(method), Path: route, Params: reactParams(item, op), HasBody: body, BodyFields: fields, Public: public[op.OperationID]}
		}
	}
	return ops
}
