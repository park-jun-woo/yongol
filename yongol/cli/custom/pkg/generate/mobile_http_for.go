//ff:func feature=generate type=parser control=iteration dimension=2
//ff:what mobileHTTPFor — OpenAPI 문서의 operation을 경로·메서드 순으로 모바일 호출 값으로 만든다
package generate

import (
	"maps"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/openapi"
)

// mobileHTTPFor reads every operation of doc in the order of path and
// method. prefix is the route prefix of the app without a closing slash and
// mode the auth mode of the server.
func mobileHTTPFor(doc *openapi.Document, prefix, mode string) ([]mobileHTTP, error) {
	var out []mobileHTTP
	items := doc.T.Paths.Map()
	for _, route := range slices.Sorted(maps.Keys(items)) {
		ops := items[route].Operations()
		for _, method := range slices.Sorted(maps.Keys(ops)) {
			h, err := mobileOperationFor(doc, items[route], ops[method], method, mode)
			if err != nil {
				return nil, err
			}
			h.Path = prefix + route
			out = append(out, h)
		}
	}
	return out, nil
}
