//ff:func feature=huoa type=util control=iteration dimension=2
//ff:what appOperations — 한 app OpenAPI 문서의 operation 전부를 경로·메서드 순으로 펼친다(실효 보안 유무 포함)
package huoa

import (
	"maps"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/openapi"
)

// appOperations flattens every operation of doc, in route order and
// then method order, tagging each with app and whether its effective
// security is not empty (protected).
func appOperations(app string, doc *openapi.Document) []operation {
	var out []operation
	paths := doc.T.Paths.Map()
	for _, route := range slices.Sorted(maps.Keys(paths)) {
		ops := paths[route].Operations()
		for _, method := range slices.Sorted(maps.Keys(ops)) {
			out = append(out, operation{App: app, Method: method, Route: route, ID: ops[method].OperationID, Op: ops[method], Protected: protected(doc.T, ops[method]), KeyHeaders: openapi.KeyUseOf(doc.T, ops[method]).Headers})
		}
	}
	return out
}
