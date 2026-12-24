//ff:func feature=ftoa type=util control=iteration dimension=2
//ff:what appOperations — 한 app OpenAPI 문서의 operation 전부를 경로·메서드 순으로 펼친다
package ftoa

import (
	"maps"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/openapi"
)

// appOperations flattens every operation of doc, in route order and
// then method order, tagging each with app.
func appOperations(app string, doc *openapi.Document) []operation {
	var out []operation
	paths := doc.T.Paths.Map()
	for _, route := range slices.Sorted(maps.Keys(paths)) {
		ops := paths[route].Operations()
		for _, method := range slices.Sorted(maps.Keys(ops)) {
			op := ops[method]
			out = append(out, operation{App: app, Method: method, Route: route, ID: op.OperationID, Op: op, Anonymous: anonymous(doc.T, op)})
		}
	}
	return out
}
