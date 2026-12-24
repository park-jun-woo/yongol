//ff:func feature=generate type=util control=iteration dimension=2
//ff:what keyOpsOf — OpenAPI 문서에서 API 키를 받는 op과 그 gin 경로, Bearer 키의 접두어를 모은다
package generate

import (
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/park-jun-woo/yongol/pkg/openapi"
)

// keyOpsOf returns the operations of doc that take API keys, their routes
// under the route prefix of the app and the prefixes of the keys they take
// as bearer tokens. bearerOnly leaves out the operations that take none of
// those.
func keyOpsOf(doc *openapi3.T, prefix string, bearerOnly bool) (ops []keyOpData, routes []keyRouteData, prefixes []string) {
	for route, item := range doc.Paths.Map() {
		for method, op := range item.Operations() {
			use, bearer := openapi.KeyUseOf(doc, op), openapi.BearerKeys(doc, op)
			if len(use.Headers) == 0 || bearerOnly && len(bearer) == 0 {
				continue
			}
			prefixes = append(prefixes, bearer...)
			ops = append(ops, keyOpData{ID: op.OperationID, Header: use.Headers[0], Scopes: fmt.Sprintf("%#v", use.Scopes), Token: use.Token})
			routes = append(routes, keyRouteData{Route: method + " " + ginPath(prefix, route), Header: use.Headers[0]})
		}
	}
	return ops, routes, prefixes
}
