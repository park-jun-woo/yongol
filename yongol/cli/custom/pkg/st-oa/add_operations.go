//ff:func feature=stoa type=util control=iteration dimension=2
//ff:what addOperations — 한 app OpenAPI 문서의 operation을 (app, operationId) 색인에 넣는다
package stoa

import (
	"maps"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/openapi"
)

// addOperations indexes every operation of doc that has an operationId
// under (app, operationId). With a duplicated operationId (an OpenAPI
// error of its own) the last one in route and method order wins.
func addOperations(in *input, app string, doc *openapi.Document) {
	paths := doc.T.Paths.Map()
	for _, route := range slices.Sorted(maps.Keys(paths)) {
		ops := paths[route].Operations()
		for _, method := range slices.Sorted(maps.Keys(ops)) {
			op := ops[method]
			if op.OperationID == "" {
				continue
			}
			in.Ops[opKey{App: app, ID: op.OperationID}] = operation{App: app, ID: op.OperationID, Method: method, Route: route, Op: op, Item: paths[route]}
		}
	}
}
