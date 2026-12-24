//ff:func feature=openapi type=util control=iteration dimension=2
//ff:what requestBodyFields — 모든 operation 요청 본문의 property(중첩·배열·구성원 포함, 같은 스키마는 한 번)
package openapi

import "github.com/getkin/kin-openapi/openapi3"

// requestBodyFields returns the properties of every request body schema
// of the document, nested ones included, each property schema once (a
// component used by several bodies is listed once).
func requestBodyFields(t *openapi3.T) []bodyField {
	seen := map[*openapi3.Schema]bool{}
	var out []bodyField
	for _, key := range pathKeys(t) {
		for _, op := range t.Paths.Value(key).Operations() {
			if op.RequestBody == nil || op.RequestBody.Value == nil {
				continue
			}
			for _, ref := range contentSchemas(op.RequestBody.Value.Content) {
				out = collectBodyFields(ref, seen, out)
			}
		}
	}
	return out
}
