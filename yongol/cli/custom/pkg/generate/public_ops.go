//ff:func feature=generate type=util control=iteration dimension=2
//ff:what publicOps — OpenAPI 보안 요구가 비어 있는 op(operationId, 정렬)
package generate

import (
	"sort"

	"github.com/getkin/kin-openapi/openapi3"
)

// publicOps returns, sorted, the operationIds whose effective security
// (the operation's, else the document's) is empty: they need no token.
func publicOps(doc *openapi3.T) []string {
	var ops []string
	for _, item := range doc.Paths.Map() {
		for _, op := range item.Operations() {
			sec := doc.Security
			if op.Security != nil {
				sec = *op.Security
			}
			ops = append(ops, publicID(op.OperationID, sec)...)
		}
	}
	sort.Strings(ops)
	return ops
}
