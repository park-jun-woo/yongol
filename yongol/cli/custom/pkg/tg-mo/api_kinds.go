//ff:func feature=tgmo type=util control=iteration dimension=3
//ff:what apiKinds — app OpenAPI의 operation마다 request·query 필드 꼴(operationId로, app·경로·메서드 순 처음 것)
package tgmo

import (
	"maps"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/openapi"
)

// apiKinds maps the operationId of every operation of apis (keyed by
// app) to its opKinds. A TANGDOWN endpoint named after an operationId is
// bound to that operation; when two operations share an id, the first in
// app, route and method order wins. Operations without an id are left
// out.
func apiKinds(apis map[string]*openapi.Document) map[string]opKinds {
	out := map[string]opKinds{}
	for _, app := range slices.Sorted(maps.Keys(apis)) {
		doc := apis[app]
		if doc == nil || doc.T == nil || doc.T.Paths == nil {
			continue
		}
		paths := doc.T.Paths.Map()
		for _, route := range slices.Sorted(maps.Keys(paths)) {
			ops := paths[route].Operations()
			for _, method := range slices.Sorted(maps.Keys(ops)) {
				if _, seen := out[ops[method].OperationID]; ops[method].OperationID != "" && !seen {
					out[ops[method].OperationID] = operationKinds(paths[route], ops[method])
				}
			}
		}
	}
	return out
}
